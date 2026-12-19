package jpeg

import (
	"bytes"
	"encoding/binary"
	"image"
	stdjpeg "image/jpeg"
	"testing"
)

func TestInspect(t *testing.T) {
	var buf bytes.Buffer
	if err := stdjpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 45, 33)), nil); err != nil {
		t.Fatal(err)
	}
	data := buf.Bytes()
	h, err := Inspect(data)
	if err != nil || h.Size != image.Pt(45, 33) || h.MCU != image.Pt(16, 16) || h.Orientation != 1 {
		t.Fatal(h, err)
	}
	for i := range data {
		if _, err := Inspect(data[:i]); err == nil {
			t.Fatal(i)
		}
	}
	for _, order := range []binary.ByteOrder{binary.LittleEndian, binary.BigEndian} {
		p := make([]byte, 38)
		if order == be {
			copy(p, "MM")
		} else {
			copy(p, "II")
		}
		order.PutUint16(p[2:], 42)
		order.PutUint32(p[4:], 8)
		order.PutUint16(p[8:], 2)
		for i, tag := range []uint16{0x112, 0x100} {
			entry := p[10+12*i:]
			order.PutUint16(entry, tag)
			order.PutUint16(entry[2:], 3)
			order.PutUint32(entry[4:], 1)
		}
		for i := 0; i <= 9; i++ {
			order.PutUint16(p[18:], uint16(i))
			got, err := exif(p, image.Pt(39, 26), nil)
			if i == 0 || i == 9 {
				if err == nil {
					t.Fatal(i)
				}
				continue
			}
			if err != nil || got != i || order.Uint16(p[30:]) != 39 {
				t.Fatal(i, got, err)
			}
		}
	}
}

func TestMetadata(t *testing.T) {
	p := []byte(`<x tiff:ImageWidth="222"><exif:PixelYDimension>77</exif:PixelYDimension></x>`)
	got, err := updateXMP(p, image.Pt(12, 8))
	if err != nil || string(got) != `<x tiff:ImageWidth="12"><exif:PixelYDimension>8</exif:PixelYDimension></x>` {
		t.Fatal(string(got), err)
	}
	b := make([]byte, 40)
	be.PutUint32(b, 4)
	be.PutUint16(b[4:], 2)
	for i, n := range []uint32{34, 6} {
		off := 6 + 12*i
		be.PutUint16(b[off:], uint16(0x201+i))
		be.PutUint16(b[off+2:], 4)
		be.PutUint32(b[off+4:], 1)
		be.PutUint32(b[off+8:], n)
	}
	copy(b[34:], []byte{255, 216, 1, 1, 255, 217})
	if err := removeThumbnail(b, be, 0); err != nil || !bytes.Equal(b, make([]byte, 40)) {
		t.Fatal(err)
	}
}

func TestRepeatedOrientation(t *testing.T) {
	// Some cameras edited by QuickTime have duplicate, identical tags.
	p := make([]byte, 38)
	copy(p, "MM\x00*")
	be.PutUint32(p[4:], 8)
	be.PutUint16(p[8:], 2)
	for _, i := range []int{10, 22} {
		be.PutUint16(p[i:], 0x112)
		be.PutUint16(p[i+2:], 3)
		be.PutUint32(p[i+4:], 1)
		be.PutUint16(p[i+8:], 6)
	}
	if o, err := exif(p, image.Point{}, nil); err != nil || o != 6 {
		t.Fatal(o, err)
	}
	be.PutUint16(p[30:], 3)
	if _, err := exif(p, image.Point{}, nil); err == nil {
		t.Fatal("conflicting orientation")
	}
}

func TestUnspecifiedPhoneOrientation(t *testing.T) {
	for _, order := range []binary.ByteOrder{binary.LittleEndian, binary.BigEndian} {
		p := make([]byte, 26)
		if order == be {
			copy(p, "MM")
		} else {
			copy(p, "II")
		}
		order.PutUint16(p[2:], 42)
		order.PutUint32(p[4:], 8)
		order.PutUint16(p[8:], 1)
		order.PutUint16(p[10:], 0x112)
		order.PutUint16(p[12:], 4)
		order.PutUint32(p[14:], 1)
		original := bytes.Clone(p)
		if o, err := exif(p, image.Point{}, nil); err != nil || o != 1 || !bytes.Equal(original, p) {
			t.Fatal(o, err)
		}
		if o, err := exif(p, image.Pt(12, 8), nil); err != nil || o != 1 || order.Uint16(p[12:]) != 3 || order.Uint16(p[18:]) != 1 {
			t.Fatal(o, err)
		}
		order.PutUint32(original[18:], 9)
		if _, err := exif(original, image.Point{}, nil); err == nil {
			t.Fatal("unexpected LONG orientation accepted")
		}
	}
}

func TestExtendedSequential(t *testing.T) {
	var buf bytes.Buffer
	if err := stdjpeg.Encode(&buf, image.NewGray(image.Rect(0, 0, 45, 33)), nil); err != nil {
		t.Fatal(err)
	}
	data := buf.Bytes()
	offset := bytes.Index(data, []byte{0xff, 0xc0})
	if offset < 0 {
		t.Fatal("missing SOF0")
	}
	data[offset+1] = 0xc1
	h, err := Inspect(data)
	if err != nil || h.Progressive || h.Size != image.Pt(45, 33) {
		t.Fatal(h, err)
	}
	data[offset+4] = 12
	if _, err := Inspect(data); err == nil {
		t.Fatal("expected 12-bit SOF rejection")
	}
}
