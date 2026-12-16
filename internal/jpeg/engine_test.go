package jpeg

import (
	"bytes"
	"context"
	"errors"
	"image"
	stdjpeg "image/jpeg"
	"os/exec"
	"testing"
)

func TestEngine(t *testing.T) {
	path, err := exec.LookPath("jpegtran")
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := stdjpeg.Encode(&buf, image.NewGray(image.Rect(0, 0, 45, 33)), nil); err != nil {
		t.Fatal(err)
	}
	r := image.Rect(8, 8, 41, 30)
	source := buf.Bytes()
	original := bytes.Clone(source)
	data, err := Crop(t.Context(), path, source, r)
	if err != nil {
		t.Fatal(err)
	}
	img, err := stdjpeg.Decode(bytes.NewReader(data))
	if err != nil || img.Bounds().Size() != r.Size() || !bytes.Equal(source, original) {
		t.Fatal(err)
	}
	if _, err := Crop(t.Context(), path, source, r.Add(image.Pt(1, 0))); err == nil {
		t.Fatal("unaligned crop")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Crop(ctx, path, source, r); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	broken := append(bytes.Clone(source[:len(source)-5]), 0xff, 0xd9)
	if _, err := Crop(t.Context(), path, broken, r); err == nil {
		t.Fatal("corrupt scan")
	}
}

func TestExifDimensions(t *testing.T) {
	path, err := exec.LookPath("jpegtran")
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := stdjpeg.Encode(&buf, image.NewGray(image.Rect(0, 0, 45, 33)), nil); err != nil {
		t.Fatal(err)
	}
	// IFD0 has ImageWidth, ImageLength and a pointer to the EXIF subdirectory.
	p := make([]byte, 80)
	copy(p, "MM\x00*")
	be.PutUint32(p[4:], 8)
	be.PutUint16(p[8:], 3)
	be.PutUint16(p[50:], 2)
	entry := func(i int, tag uint16, value uint32) {
		be.PutUint16(p[i:], tag)
		be.PutUint16(p[i+2:], 4)
		be.PutUint32(p[i+4:], 1)
		be.PutUint32(p[i+8:], value)
	}
	entry(10, 0x100, 45)
	entry(22, 0x101, 33)
	entry(34, 0x8769, 50)
	entry(52, 0xa002, 45)
	entry(64, 0xa003, 33)
	source := bytes.Join([][]byte{[]byte("\xff\xd8\xff\xe1\x00\x58Exif\x00\x00"), p, buf.Bytes()[2:]}, nil)
	original := bytes.Clone(source)
	r := image.Rect(8, 8, 41, 30)
	result, err := Crop(t.Context(), path, source, r)
	if err != nil || !bytes.Equal(source, original) {
		t.Fatal(err)
	}
	for i, want := range map[int]uint32{18: 33, 30: 22, 60: 33, 72: 22} {
		if got := be.Uint32(result[12+i:]); got != want {
			t.Fatal(i, got)
		}
	}
	be.PutUint32(source[12+46:], 80)
	if _, err := Crop(t.Context(), path, source, r); err == nil {
		t.Fatal("unhandled thumbnail")
	}
}
