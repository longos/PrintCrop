package jpeg

import (
	"bytes"
	"errors"
	"image"
	stdjpeg "image/jpeg"
	"os/exec"
	"slices"
	"testing"
)

func TestCropPhotoshopAndExtendedXMP(t *testing.T) {
	binary, err := exec.LookPath("jpegtran")
	if err != nil {
		t.Fatal(err)
	}
	const photoshopSignature = "Photoshop 3.0\x00"
	resource := func(id byte, value []byte) []byte {
		b := []byte{'8', 'B', 'I', 'M', 4, id, 2, 'n', 'm', 0, 0, 0, 0, byte(len(value))}
		b = append(b, value...)
		if len(value)%2 != 0 {
			b = append(b, 0)
		}
		return b
	}
	// The IPTC resource contains bytes that look like a thumbnail header.
	iptc := resource(4, []byte("8BIM\x04\x0ctext!"))
	photoshop := slices.Concat([]byte(photoshopSignature), resource(9, []byte("old")), iptc, resource(12, []byte("old2")))
	marker := func(code byte, payload []byte) []byte {
		t.Helper()
		m, err := segment(code, payload)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}

	sourceXML := []byte(`<x xmlns:tiff="http://ns.adobe.com/tiff/1.0/" tiff:ImageWidth="101"><other>` +
		string(bytes.Repeat([]byte{'a'}, 66_000)) + `</other></x>`)
	expectedXML := bytes.Replace(sourceXML, []byte(`"101"`), []byte(`"93"`), 1)
	id := xmpDigest(sourceXML)
	mainXMP := marker(0xe1, []byte(standardXMPSignature+`<X xmlns:note="http://ns.adobe.com/xmp/note/"><note:HasExtendedXMP>`+id+`</note:HasExtendedXMP></X>`))
	chunk := func(start, end int) []byte {
		payload := append([]byte(extendedXMPSignature+id), make([]byte, 8)...)
		be.PutUint32(payload[extendedXMPHeader-8:], uint32(len(sourceXML)))
		be.PutUint32(payload[extendedXMPHeader-4:], uint32(start))
		return marker(0xe1, append(payload, sourceXML[start:end]...))
	}

	var buf bytes.Buffer
	if err := stdjpeg.Encode(&buf, image.NewGray(image.Rect(0, 0, 101, 75)), nil); err != nil {
		t.Fatal(err)
	}
	first, second := chunk(0, 40000), chunk(40000, len(sourceXML))
	ps := marker(0xed, photoshop)
	source := slices.Concat(buf.Bytes()[:2], mainXMP, second, ps, first, buf.Bytes()[2:])
	original := bytes.Clone(source)
	rect := image.Rect(8, 8, 101, 70)
	out, err := Crop(t.Context(), binary, source, rect)
	if err != nil || !bytes.Equal(source, original) {
		t.Fatal(err)
	}
	h, err := parse(out, image.Point{})
	if err != nil || h.Size != rect.Size() || len(h.markers) != 4 {
		t.Fatalf("output size %v, %d markers, error %v", h.Size, len(h.markers), err)
	}
	if !bytes.Equal(h.markers[3], marker(0xed, append([]byte(photoshopSignature), iptc...))) {
		t.Fatal("expected only the IPTC resource")
	}
	chunkID := xmpDigest(expectedXML)
	if !bytes.Equal(h.markers[0], bytes.Replace(mainXMP, []byte(id), []byte(chunkID), 1)) {
		t.Fatal("primary link was not updated")
	}
	var packet []byte
	for _, m := range h.markers[1:3] {
		p := m[4:]
		if !bytes.HasPrefix(p, []byte(extendedXMPSignature+chunkID)) ||
			be.Uint32(p[extendedXMPHeader-8:]) != uint32(len(expectedXML)) ||
			be.Uint32(p[extendedXMPHeader-4:]) != uint32(len(packet)) {
			t.Fatal("invalid extension header")
		}
		packet = append(packet, p[extendedXMPHeader:]...)
	}
	if !bytes.Equal(packet, expectedXML) {
		t.Fatal("unexpected extension contents")
	}
	if _, err := Crop(t.Context(), binary, out, image.Rect(0, 0, 93, 62)); err != nil {
		t.Fatal("cannot read exported metadata:", err)
	}
	corrupt := bytes.Clone(second)
	corrupt[len(corrupt)-1] ^= 1
	for name, extra := range map[string][][]byte{
		"missing chunk": {mainXMP, first},
		"missing link":  {first, second},
		"missing data":  {mainXMP},
		"overlap":       {mainXMP, first, first, second},
		"digest":        {mainXMP, first, corrupt},
	} {
		t.Run(name, func(t *testing.T) {
			bad := bytes.Join(append(append([][]byte{buf.Bytes()[:2]}, extra...), buf.Bytes()[2:]), nil)
			_, err := Crop(t.Context(), binary, bad, rect)
			if !errors.Is(err, errExtendedXMP) {
				t.Fatal(err)
			}
		})
	}
	if _, err := removePhotoshopThumbnails(photoshop[:len(photoshop)-1]); !errors.Is(err, errPhotoshop) {
		t.Fatal("truncated resource:", err)
	}
}
