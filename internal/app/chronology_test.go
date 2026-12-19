package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"html"
	"image"
	"image/color"
	stdjpeg "image/jpeg"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"printcrop/internal/jpeg"
)

func chronologyFixture(t *testing.T, dir, name string, orientation int, date string) string {
	t.Helper()
	img := image.NewGray(image.Rect(0, 0, 320, 160))
	for y := range 160 {
		for x := range 320 {
			shade := uint8(20)
			if x >= 160 {
				shade += 75
			}
			if y >= 80 {
				shade += 140
			}
			img.SetGray(x, y, color.Gray{Y: shade})
		}
	}
	var encoded bytes.Buffer
	if err := stdjpeg.Encode(&encoded, img, nil); err != nil {
		t.Fatal(err)
	}
	data := encoded.Bytes()
	if orientation != 0 {
		order := binary.ByteOrder(binary.LittleEndian)
		signature := "II*\x00"
		if orientation%2 == 0 {
			order, signature = binary.BigEndian, "MM\x00*"
		}
		tiff := make([]byte, 76)
		copy(tiff, signature)
		order.PutUint32(tiff[4:], 8)
		order.PutUint16(tiff[8:], 2)
		order.PutUint16(tiff[10:], 0x112)
		order.PutUint16(tiff[12:], 3)
		order.PutUint32(tiff[14:], 1)
		order.PutUint16(tiff[18:], uint16(orientation))
		order.PutUint16(tiff[22:], 0x8769)
		order.PutUint16(tiff[24:], 4)
		order.PutUint32(tiff[26:], 1)
		order.PutUint32(tiff[30:], 38)
		if date != "" {
			order.PutUint16(tiff[38:], 1)
			order.PutUint16(tiff[40:], 0x9003)
			order.PutUint16(tiff[42:], 2)
			order.PutUint32(tiff[44:], 20)
			order.PutUint32(tiff[48:], 56)
			copy(tiff[56:], date)
		}
		payload := append([]byte("Exif\x00\x00"), tiff...)
		app1 := []byte{0xff, 0xe1, 0, byte(len(payload) + 2)}
		data = bytes.Join([][]byte{data[:2], app1, payload, data[2:]}, nil)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func waitBatch(t *testing.T, batch *Batch) Progress {
	t.Helper()
	for range 1000 {
		if state := batch.Progress(); !state.Running {
			return state
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("batch did not finish")
	return Progress{}
}

func TestStandaloneChronology(t *testing.T) {
	dir, dst := t.TempDir(), t.TempDir()
	first := chronologyFixture(t, dir, "a & b.jpg", 6, "2024:02:29 21:43:55")
	second := chronologyFixture(t, dir, "mirror.jpg", 2, "2023:10:03 09:00:00")
	unknown := chronologyFixture(t, dir, "bad time.jpg", 1, "2024:02:30 21:43:55")
	noTime := chronologyFixture(t, dir, "no time.jpg", 1, "")
	noEXIF := chronologyFixture(t, dir, "no EXIF.jpg", 0, "")
	paths := []string{first, second, unknown, noTime, noEXIF}
	before := readChronologyInputs(t, paths)
	p := Load(1, first)
	if err := p.Edit("10x15", "portrait", .5, .5, .4); err != nil || max(p.CW, p.CH) >= 240 || p.Status != "new" {
		t.Fatal("fixture should have a small unapproved crop", p, err)
	}

	var batch Batch
	if err := batch.StartChronology(t.Context(), paths, dst); err != nil {
		t.Fatal(err)
	}
	state := waitBatch(t, &batch)
	if h := state.HTML; state.JPEG || h == nil || h.Error != "" || h.Included != 4 || h.NoEXIF != 1 || h.Unreadable != 0 {
		t.Fatalf("unexpected report: %+v %+v", state, h)
	}
	path := filepath.Join(dst, chronologyName)
	report, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"a &amp; b.jpg", "2024-02-29", "21:43:55", "2023-10-03", "09:00:00"} {
		if !bytes.Contains(report, []byte(want)) {
			t.Fatal("missing markup", want)
		}
	}
	if bytes.Count(report, []byte("Brak daty wykonania")) != 2 || bytes.Contains(report, []byte(dir)) || bytes.Contains(report, []byte("no EXIF.jpg")) {
		t.Fatal("incorrect missing-time handling or disclosed source path")
	}
	imgs := regexp.MustCompile(`src="data:image/jpeg;base64,([^"]+)"`).FindAllSubmatch(report, -1)
	if len(imgs) != 4 {
		t.Fatal("report is missing embedded images", len(imgs))
	}
	for i, want := range []struct {
		w, h    int
		corners [4]int
	}{
		{120, 240, [4]int{160, 20, 235, 95}}, // EXIF 6 rotates the full source clockwise.
		{240, 120, [4]int{95, 20, 235, 160}}, // EXIF 2 mirrors it horizontally.
	} {
		raw, err := base64.StdEncoding.DecodeString(html.UnescapeString(string(imgs[i][1])))
		if err != nil {
			t.Fatal(err)
		}
		image, capture, err := jpeg.InspectCapture(raw)
		if err != nil || capture.HasEXIF || image.Orientation != 1 {
			t.Fatal("thumbnail carries EXIF or unreadable JPEG", err)
		}
		img, err := stdjpeg.Decode(bytes.NewReader(raw))
		if err != nil || img.Bounds().Size().X != want.w || img.Bounds().Size().Y != want.h {
			t.Fatal("thumbnail dimensions", err)
		}
		for j, point := range [4][2]int{{10, 10}, {want.w - 10, 10}, {10, want.h - 10}, {want.w - 10, want.h - 10}} {
			value := int(color.GrayModel.Convert(img.At(point[0], point[1])).(color.Gray).Y)
			if delta := value - want.corners[j]; delta < -5 || delta > 5 {
				t.Fatal("orientation changed corner", i, j, value)
			}
		}
	}
	entries, err := os.ReadDir(dst)
	if err != nil || len(entries) != 1 || entries[0].Name() != chronologyName {
		t.Fatal("unexpected output from standalone report", entries, err)
	}
	if err := batch.StartChronology(t.Context(), paths, dst); err != nil {
		t.Fatal(err)
	}
	if h := waitBatch(t, &batch).HTML; h == nil || !strings.Contains(h.Error, "już istnieje") {
		t.Fatal("colliding report was not rejected", h)
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, report) {
		t.Fatal("existing report changed", err)
	}
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	cancelDir := t.TempDir()
	if err := batch.StartChronology(cancelled, paths, cancelDir); err != nil {
		t.Fatal(err)
	}
	if s := waitBatch(t, &batch); !s.Cancelled || s.HTML == nil || s.HTML.Error == "" {
		t.Fatal("report cancellation was not shown", s)
	}
	if entries, err := os.ReadDir(cancelDir); err != nil || len(entries) != 0 {
		t.Fatal("cancelled report left output", entries, err)
	}
	checkChronologyInputs(t, before)
}

func TestChronologyWithJPEGExport(t *testing.T) {
	engine, err := exec.LookPath("jpegtran")
	if err != nil {
		t.Fatal(err)
	}
	src := t.TempDir()
	first := chronologyFixture(t, src, "first.jpg", 1, "2024:01:02 22:30:01")
	second := chronologyFixture(t, src, "second.jpg", 1, "2023:01:03 06:40:00")
	before := readChronologyInputs(t, []string{first, second})
	picked, ready := Load(1, first), Load(2, second)
	if picked.Error != "" || ready.Error != "" {
		t.Fatal("invalid fixture", picked.Error, ready.Error)
	}
	if err := ready.Mark("approved", false); err != nil {
		t.Fatal(err)
	}
	var batch Batch
	for _, test := range []struct {
		photo             Photo
		selected, include bool
		collision         bool
		wantTime          string
	}{
		{picked, true, true, false, "22:30:01"},
		{ready, false, true, false, "06:40:00"},
		{ready, false, false, false, ""},
		{picked, true, true, true, ""},
	} {
		dst := t.TempDir()
		path := filepath.Join(dst, chronologyName)
		if test.collision {
			if err := os.WriteFile(path, []byte("existing"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		opts := jpeg.Options{StripMetadata: true}
		if err := batch.Start(t.Context(), []Photo{test.photo}, test.selected, engine, dst, opts, test.include); err != nil {
			t.Fatal(err)
		}
		s := waitBatch(t, &batch)
		if s.Done != 1 || s.Results[0].Error != "" || (s.HTML != nil) != test.include {
			t.Fatalf("unexpected JPEG or HTML state: %+v", s)
		}
		raw, err := os.ReadFile(filepath.Join(dst, test.photo.Name))
		if err != nil || bytes.Contains(raw, []byte("Exif\x00")) {
			t.Fatal("private JPEG export failed", err)
		}
		html, err := os.ReadFile(path)
		switch {
		case test.collision:
			if s.HTML.Error == "" || err != nil || string(html) != "existing" {
				t.Fatal("HTML collision should preserve existing report and allow JPEG", err)
			}
		case test.include:
			if s.HTML.Error != "" || s.HTML.Included != 1 || err != nil || !bytes.Contains(html, []byte(test.wantTime)) {
				t.Fatal("report missing original EXIF value", s.HTML, err)
			}
		default:
			if !os.IsNotExist(err) {
				t.Fatal("declining report should not write HTML", err)
			}
			if err := batch.Start(t.Context(), []Photo{test.photo}, test.selected, engine, dst, opts, true); err != nil {
				t.Fatal(err)
			}
			if s := waitBatch(t, &batch); s.Done != 0 || s.Skipped != 1 || s.HTML == nil || s.HTML.Error == "" {
				t.Fatal("completed copies must stay out of both queues", s)
			}
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatal("duplicate export produced an HTML file", err)
			}
		}
	}
	checkChronologyInputs(t, before)
}

func readChronologyInputs(t *testing.T, paths []string) map[string][]byte {
	t.Helper()
	inputs := make(map[string][]byte)
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		inputs[path] = data
	}
	return inputs
}

func checkChronologyInputs(t *testing.T, inputs map[string][]byte) {
	t.Helper()
	for path, data := range inputs {
		if current, err := os.ReadFile(path); err != nil || !bytes.Equal(current, data) {
			t.Fatal("original changed", err)
		}
	}
}
