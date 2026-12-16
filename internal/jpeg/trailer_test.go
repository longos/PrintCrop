package jpeg

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	stdjpeg "image/jpeg"
	"os/exec"
	"slices"
	"testing"
)

type sefTestRecord struct {
	code        uint16
	name, value string
}

func makeSEFTrailer(records ...sefTestRecord) []byte {
	le := binary.LittleEndian
	var trailer []byte
	starts := make([]int, len(records))
	for i, record := range records {
		starts[i] = len(trailer)
		trailer = le.AppendUint32(trailer, uint32(record.code)<<16)
		trailer = le.AppendUint32(trailer, uint32(len(record.name)))
		trailer = append(trailer, record.name...)
		trailer = append(trailer, record.value...)
	}
	dirStart := len(trailer)
	trailer = append(trailer, "SEFH"...)
	trailer = le.AppendUint32(trailer, 107)
	trailer = le.AppendUint32(trailer, uint32(len(records)))
	// The directory can list records in a different order than their data.
	for i := len(records) - 1; i >= 0; i-- {
		record := records[i]
		trailer = le.AppendUint32(trailer, uint32(record.code)<<16)
		trailer = le.AppendUint32(trailer, uint32(dirStart-starts[i]))
		trailer = le.AppendUint32(trailer, uint32(8+len(record.name)+len(record.value)))
	}
	trailer = le.AppendUint32(trailer, uint32(len(trailer)-dirStart))
	return append(trailer, "SEFT"...)
}

func TestCropTrailer(t *testing.T) {
	engine, err := exec.LookPath("jpegtran")
	if err != nil {
		t.Fatal(err)
	}
	var encoded bytes.Buffer
	if err := stdjpeg.Encode(&encoded, image.NewGray(image.Rect(0, 0, 45, 33)), nil); err != nil {
		t.Fatal(err)
	}
	base := encoded.Bytes()
	rect := image.Rect(8, 8, 41, 30)
	record := sefTestRecord{0x0a01, "Image_UTC_Data", "1234567890123"}
	sef := makeSEFTrailer(record, sefTestRecord{0x0aa1, "MCC_Data", "260"})
	source := slices.Concat(base, sef)
	original := bytes.Clone(source)
	out, err := Crop(t.Context(), engine, source, rect)
	if err != nil {
		t.Fatal(err)
	}
	h, err := parse(out, image.Point{})
	if err != nil || h.Size != rect.Size() || h.end == len(base) ||
		!bytes.Equal(out[h.end:], sef) || !bytes.Equal(source, original) {
		t.Fatalf("unexpected JPEG or relocated SEF: size %v, end %d, error %v", h.Size, h.end, err)
	}

	le := binary.LittleEndian
	dir := len(sef) - 8 - int(le.Uint32(sef[len(sef)-8:]))
	outOfRange := bytes.Clone(sef)
	le.PutUint32(outOfRange[dir+16:], uint32(dir)+1)
	gap := append([]byte{0}, sef...)
	unknown := makeSEFTrailer(record, sefTestRecord{0x0ce1, "Gallery_DC_Data", "opaque"})
	for _, example := range []struct {
		trailer []byte
		err     error
	}{
		{outOfRange, errSEF}, {gap, errSEF}, {unknown, errSEFRecord},
	} {
		if _, err := Crop(t.Context(), engine, slices.Concat(base, example.trailer), rect); !errors.Is(err, example.err) {
			t.Fatalf("got %v, want %v", err, example.err)
		}
	}

	packet, err := segment(0xe1, []byte(standardXMPSignature+
		`<Description xmlns:c="http://ns.google.com/photos/1.0/camera/" c:MotionPhoto="1"/>`))
	if err != nil {
		t.Fatal(err)
	}
	motion := slices.Concat(base[:2], packet, base[2:], []byte("opaque attachment"))
	if _, err := Crop(t.Context(), engine, motion, rect); !errors.Is(err, errMotion) {
		t.Fatal("wanted a Motion Photo error, got", err)
	}
	for _, src := range [][]byte{source, motion} {
		private, err := CropWithOptions(t.Context(), engine, src, rect, Options{StripMetadata: true})
		if err != nil {
			t.Fatal(err)
		}
		got, err := parse(private, image.Point{})
		if err != nil || got.end != len(private) || got.Size != rect.Size() || len(got.markers) != 1 || string(got.markers[0]) != neutralJFIF {
			t.Fatal("unexpected private output", got.Info, err)
		}
	}
}

func TestDeclaresMotionPhoto(t *testing.T) {
	for _, test := range []struct {
		xml  string
		want bool
	}{
		{`<x xmlns:c="http://ns.google.com/photos/1.0/camera/" c:MotionPhoto="0"/>`, false},
		{`<x xmlns:c="http://ns.google.com/photos/1.0/camera/" c:MicroVideo="1"/>`, true},
		{`<x xmlns:c="http://ns.google.com/photos/1.0/camera/"><c:MotionPhoto>1</c:MotionPhoto></x>`, true},
		{`<x xmlns:c="urn:other" c:MotionPhoto="1"/>`, false},
	} {
		if got := declaresMotionPhoto([]byte(test.xml)); got != test.want {
			t.Errorf("%s: got %t, want %t", test.xml, got, test.want)
		}
	}
}
