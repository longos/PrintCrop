//go:build desktop

package main

import (
	"bytes"
	"image"
	"image/jpeg"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"printcrop/internal/app"
)

func TestPrivateDesktop(t *testing.T) {
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, 45, 33)), nil); err != nil {
		t.Fatal(err)
	}
	source := bytes.Join([][]byte{b.Bytes()[:2], []byte("\xff\xfe\x00\x08secret"), b.Bytes()[2:], []byte("trailer")}, nil)
	src := filepath.Join(t.TempDir(), "photo.jpg")
	if err := os.WriteFile(src, source, 0600); err != nil {
		t.Fatal(err)
	}
	bin, err := exec.LookPath("jpegtran")
	if err != nil {
		t.Fatal(err)
	}
	d := Desktop{paths: []string{src}, engine: bin, preview: app.NewPreview(), photos: map[int]app.Photo{}}
	p, err := d.Load(0)
	if err != nil || p.Error != "" {
		t.Fatal(err, p.Error)
	}
	if _, err := d.Preview(t.Context(), p.ID, "proof", false); err == nil {
		t.Fatal("standard export must not drop trailer")
	}
	if _, err := d.Preview(t.Context(), p.ID, "proof", true); err != nil {
		t.Fatal(err)
	}
	for _, selected := range []bool{true, false} {
		d.dir = t.TempDir()
		ids := []int{p.ID}
		if !selected {
			if _, err := d.Mark(ids, "approved", false); err != nil {
				t.Fatal(err)
			}
		}
		if err := d.Export(ids, selected, true); err != nil {
			t.Fatal(err)
		}
		for range 500 {
			if !d.Progress().Running {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		s := d.Progress()
		if !s.Stripped || s.Running || s.Done != 1 || s.Results[0].Error != "" {
			t.Fatal(s)
		}
		out, err := os.ReadFile(filepath.Join(d.dir, p.Name))
		if err != nil || bytes.Contains(out, []byte("secret")) || bytes.Contains(out, []byte("trailer")) {
			t.Fatal("private output", err)
		}
		if _, err := jpeg.Decode(bytes.NewReader(out)); err != nil {
			t.Fatal(err)
		}
	}
}
