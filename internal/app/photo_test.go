package app

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"os/exec"
	"path/filepath"
	engine "printcrop/internal/jpeg"
	"strings"
	"testing"
	"time"
)

func sample(t *testing.T, dir, name string, w, h int) string {
	t.Helper()
	path := filepath.Join(dir, name)
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(f, image.NewGray(image.Rect(0, 0, w, h)), nil); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}
func TestSeries(t *testing.T) {
	dir := t.TempDir()
	sample(t, dir, "IMG10.JPG", 300, 200)
	a := sample(t, dir, "img2.jpeg", 320, 240)
	files, err := List([]string{dir, a})
	if err != nil || len(files) != 2 || files[0] != a {
		t.Fatal(files, err)
	}
	p := Load(1, a)
	if p.Error != "" || p.Status != "new" || p.CW*2 != p.CH*3 {
		t.Fatal(p)
	}
	for _, s := range []string{"skipped", "new", "approved"} {
		if err := p.Mark(s, false); err != nil || p.Status != s {
			t.Fatal(err)
		}
	}
	if err := p.Edit("10x15", "portrait", 1, 1, .5); err != nil || p.Status != "new" || p.CW*3 != p.CH*2 || p.X+p.CW > p.W {
		t.Fatal(p, err)
	}
	if err := os.WriteFile(a, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := p.snapshot(); err == nil {
		t.Fatal("changed source accepted")
	}
	tiny := Load(2, sample(t, dir, "tiny.jpg", 1, 1))
	if tiny.Mark("approved", false) == nil || tiny.Mark("approved", true) != nil {
		t.Fatal(tiny)
	}
}

func TestPreviewBatch(t *testing.T) {
	dir, out := t.TempDir(), t.TempDir()
	bin, err := exec.LookPath("jpegtran")
	if err != nil {
		t.Fatal(err)
	}
	var photos []Photo
	v := NewPreview()
	for i := range 205 {
		p := Load(i, sample(t, dir, fmt.Sprintf("p%d.jpg", i), 61, 49))
		if i < 8 {
			p.info.Orientation = i + 1
			size := p.info.DisplaySize()
			p.W, p.H = size.X, size.Y
			if err := p.Edit("10x15", "auto", .5, .5, 1); err != nil {
				t.Fatal(err)
			}
			// The fixture itself has no orientation tag. Exercise the display transform.
			for _, mode := range []string{"detail", "proof"} {
				url, err := v.Render(t.Context(), p, mode, bin, engine.Options{})
				if err != nil {
					t.Fatal(err)
				}
				data, err := base64.StdEncoding.DecodeString(strings.Split(url, ",")[1])
				if err != nil {
					t.Fatal(err)
				}
				conf, err := jpeg.DecodeConfig(bytes.NewReader(data))
				if err != nil {
					t.Fatal(err)
				}
				w, h := p.W, p.H
				if mode == "proof" {
					w, h = p.CW, p.CH
				}
				if conf.Width != w || conf.Height != h {
					t.Fatal(conf)
				}
			}
		}
		if err := p.Mark("approved", false); err != nil {
			t.Fatal(err)
		}
		photos = append(photos, p)
	}
	files, err := List([]string{dir})
	if err != nil || len(files) != 205 {
		t.Fatal(err)
	}
	var b Batch
	wait := func() Progress {
		for range 3000 {
			if s := b.Progress(); !s.Running {
				return s
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("timeout")
		return Progress{}
	}
	if err := b.Start(t.Context(), photos, false, bin, out, engine.Options{}, false); err != nil {
		t.Fatal(err)
	}
	s := wait()
	if s.Done != 205 {
		t.Fatal(s)
	}
	for _, r := range s.Results {
		if r.Error != "" {
			t.Fatal(r)
		}
	}
	if err := b.Start(t.Context(), photos[:1], true, bin, out, engine.Options{}, false); err != nil {
		t.Fatal(err)
	}
	if s := wait(); s.Skipped != 1 || s.Done != 0 {
		t.Fatal("already exported copy was queued", s)
	}
	if err := b.Start(t.Context(), photos, false, bin, t.TempDir(), engine.Options{}, false); err != nil {
		t.Fatal(err)
	}
	b.Cancel()
	if !wait().Cancelled {
		t.Fatal("missing cancellation")
	}
}
