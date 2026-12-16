package jpeg

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	stdjpeg "image/jpeg"
	"os/exec"
	"slices"
	"testing"
)

func TestCropUltraHDR(t *testing.T) {
	engine, err := exec.LookPath("jpegtran")
	if err != nil {
		t.Fatal(err)
	}
	for name, order := range map[string]binary.ByteOrder{"MM": binary.BigEndian, "II": binary.LittleEndian} {
		t.Run(name, func(t *testing.T) {
			source, base := ultraHDRFixture(t, name, order)
			original := bytes.Clone(source)
			primary, err := parse(source, image.Point{})
			if err != nil {
				t.Fatal(err)
			}
			r := image.Rect(16, 16, 80, 64)
			out, err := Crop(t.Context(), engine, source, r)
			if err != nil || !bytes.Equal(source, original) {
				t.Fatalf("export error %v or source changed", err)
			}
			h, err := parse(out, image.Point{})
			if err != nil || h.Size != r.Size() || h.mpfBase == base {
				t.Fatal(h.Size, h.mpfBase, err)
			}
			// Read the synthetic index directly, independently of readMPIndex.
			entries := out[h.mpfBase+50:]
			gainStart := h.mpfBase + int(order.Uint32(entries[24:]))
			if int(order.Uint32(entries[4:])) != h.end || gainStart != h.end ||
				int(order.Uint32(entries[20:])) != len(out)-gainStart {
				t.Fatal("index and JPEG boundaries disagree")
			}
			aux, err := stdjpeg.Decode(bytes.NewReader(out[gainStart:]))
			if err != nil || aux.Bounds().Size() != image.Pt(32, 24) {
				t.Fatal("unexpected gain map", err)
			}

			badOffset := bytes.Clone(source)
			order.PutUint32(badOffset[base+74:], uint32(primary.end-base-1))
			badTag := bytes.Clone(source)
			order.PutUint32(badTag[base+66:], 0x10002)
			badXMP := bytes.Replace(source, []byte(`Semantic="GainMap"`), []byte(`Semantic="Private"`), 1)
			for _, bad := range []struct {
				input []byte
				rect  image.Rectangle
				err   error
			}{
				{badOffset, r, errMPFIndex},
				{badTag, r, errMPFLayout},
				{badXMP, r, errHDRMetadata},
				{source, image.Rect(8, 16, 80, 64), errHDRGeometry},  // Map starts at x=4, off iMCU.
				{source, image.Rect(16, 16, 81, 64), errHDRGeometry}, // Fractional far edge.
			} {
				if _, err := Crop(t.Context(), engine, bad.input, bad.rect); !errors.Is(err, bad.err) {
					t.Errorf("got %v, want %v", err, bad.err)
				}
			}
			private, err := CropWithOptions(t.Context(), engine, badOffset, r, Options{StripMetadata: true})
			if err != nil {
				t.Fatal(err)
			}
			p, err := parse(private, image.Point{})
			if err != nil || p.end != len(private) || p.mpfBase != 0 {
				t.Fatal("private JPEG has auxiliary data", err)
			}
		})
	}
}

func ultraHDRFixture(t *testing.T, endian string, order binary.ByteOrder) ([]byte, int) {
	t.Helper()
	marker := func(code byte, payload string) []byte {
		m, err := segment(code, []byte(payload))
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	encode := func(w, h int) []byte {
		var buf bytes.Buffer
		pixels := image.NewGray(image.Rect(0, 0, w, h))
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				pixels.SetGray(x, y, color.Gray{Y: uint8(x*11 + y*13 + x*y)})
			}
		}
		if err := stdjpeg.Encode(&buf, pixels, nil); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	g := encode(48, 36)
	gainMarker := marker(0xe1, standardXMPSignature+`<rdf:Description xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#" xmlns:h="http://ns.adobe.com/hdr-gain-map/1.0/" h:Version="1.0" h:GainMapMax="2" h:HDRCapacityMax="2"/>`)
	gain := slices.Concat(g[:2], gainMarker, g[2:])
	const directory = `<rdf:Description xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#" xmlns:h="http://ns.adobe.com/hdr-gain-map/1.0/" xmlns:c="http://ns.google.com/photos/1.0/container/" xmlns:i="http://ns.google.com/photos/1.0/container/item/" h:Version="1.0"><c:Directory><rdf:Seq><rdf:li><c:Item i:Mime="image/jpeg" i:Semantic="Primary"/></rdf:li><rdf:li><c:Item i:Mime="image/jpeg" i:Semantic="GainMap" i:Length="%d"/></rdf:li></rdf:Seq></c:Directory></rdf:Description>`
	xmp := marker(0xe1, standardXMPSignature+fmt.Sprintf(directory, len(gain)))
	// An unrelated removable marker shifts the MPF header during assembly.
	jfxx := marker(0xe0, "JFXX\x00")
	mpf := marker(0xe2, mpfSignature+string(make([]byte, 82)))
	table := mpf[8:]
	copy(table[:2], endian)
	order.PutUint16(table[2:], 42)
	order.PutUint32(table[4:], 8)
	order.PutUint16(table[8:], 3)
	for j, field := range []struct {
		kind  uint16
		count uint32
		value uint32
	}{
		{7, 4, 0}, {4, 1, 2}, {7, 32, 50},
	} {
		i := 10 + j*12
		order.PutUint16(table[i:], 0xb000+uint16(j))
		order.PutUint16(table[i+2:], field.kind)
		order.PutUint32(table[i+4:], field.count)
		order.PutUint32(table[i+8:], field.value)
	}
	copy(table[18:], "0100")
	p := encode(96, 72)
	base := 2 + len(xmp) + len(jfxx) + 8
	size := len(p) + len(xmp) + len(jfxx) + len(mpf)
	order.PutUint32(table[50:], 0x030000)
	order.PutUint32(table[54:], uint32(size-3)) // Independent XMP and EOI disambiguate stale size.
	order.PutUint32(table[70:], uint32(len(gain)))
	order.PutUint32(table[74:], uint32(size-base))
	return slices.Concat(p[:2], xmp, jfxx, mpf, p[2:], gain), base
}
