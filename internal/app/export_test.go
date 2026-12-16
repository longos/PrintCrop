//go:build integration

package app

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"printcrop/internal/crop"
	"printcrop/internal/jpeg"
)

func run(t *testing.T, input []byte, bin string, args ...string) []byte {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), bin, args...)
	cmd.Stdin = bytes.NewReader(input)
	var msg bytes.Buffer
	cmd.Stderr = &msg
	data, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s %v: %v %s", bin, args, err, msg.String())
	}
	return data
}

func fixture(t *testing.T, sampling string, progressive bool) []byte {
	ppm := []byte("P6\n101 73\n255\n")
	for y := 0; y < 73; y++ {
		for x := 0; x < 101; x++ {
			ppm = append(ppm, byte(x*y), byte(x+7*y), byte(5*x-y))
		}
	}
	args := []string{"-sample", sampling}
	if sampling == "gray" {
		args = []string{"-grayscale"}
	}
	if progressive {
		args = append(args, "-progressive")
	}
	return run(t, ppm, "cjpeg", args...)
}

func buildDCTOracle(t *testing.T) string {
	t.Helper()
	name := "check-dct"
	compiler := "cc"
	var targetFlags []string
	if runtime.GOOS == "windows" {
		name += ".exe"
		compiler = "gcc"
		targetFlags = append(targetFlags, "-municode")
	}
	oracle := filepath.Join(t.TempDir(), name)
	flags := []string{"-Wall", "-Werror", "../../testdata/check-dct.c", "-o", oracle}
	flags = append(flags, targetFlags...)
	if root := os.Getenv("PRINTCROP_JPEG"); root != "" {
		flags = append(flags, "-I"+filepath.Join(root, "include"), filepath.Join(root, "lib", "libjpeg.a"))
		if runtime.GOOS == "linux" {
			flags = append(flags, "-lm")
		}
	} else {
		flags = append(flags, strings.Fields(string(run(t, nil, "pkg-config", "--cflags", "--libs", "libjpeg")))...)
	}
	run(t, nil, compiler, flags...)
	return oracle
}

// Minimal synthetic ICC container for marker transport tests.
func profileMarker() []byte {
	profile := make([]byte, 156)
	binary.BigEndian.PutUint32(profile, 156)
	copy(profile[36:], "acsp")
	binary.BigEndian.PutUint32(profile[128:], 1)
	copy(profile[132:], "cprt")
	binary.BigEndian.PutUint32(profile[136:], 144)
	binary.BigEndian.PutUint32(profile[140:], 12)
	copy(profile[144:], "text")
	return append([]byte("\xff\xe2\x00\xacICC_PROFILE\x00\x01\x01"), profile...)
}

func metadata(o byte) []byte {
	var buf bytes.Buffer
	add := func(code byte, p string) {
		buf.Write([]byte{255, code})
		binary.Write(&buf, binary.BigEndian, uint16(len(p)+2))
		buf.WriteString(p)
	}
	add(0xe1, "Exif\x00\x00II*\x00\x08\x00\x00\x00\x01\x00\x12\x01\x03\x00\x01\x00\x00\x00"+string(o)+"\x00\x00\x00\x00\x00\x00\x00")
	buf.Write(profileMarker())
	add(0xe1, "http://ns.adobe.com/xap/1.0/\x00<x/>")
	add(0xed, "Photoshop 3.0\x00sample")
	add(0xfe, "comment")
	return buf.Bytes()
}

func TestLossless(t *testing.T) {
	path, err := exec.LookPath("jpegtran")
	if err != nil {
		t.Fatal(err)
	}
	version, err := exec.CommandContext(t.Context(), path, "-version").CombinedOutput()
	if err != nil || !bytes.HasPrefix(version, []byte("libjpeg-turbo version 3.2.1 ")) {
		t.Fatal(string(version), err)
	}
	oracle := buildDCTOracle(t)
	for sample, mcu := range map[string]image.Point{"1x1": image.Pt(8, 8), "2x1": image.Pt(16, 8), "2x2": image.Pt(16, 16), "gray": image.Pt(8, 8)} {
		for _, prog := range []bool{false, true} {
			base := fixture(t, sample, prog)
			for o := 1; o <= 8; o++ {
				t.Run(fmt.Sprintf("%s/progressive=%t/exif=%d", sample, prog, o), func(t *testing.T) {
					name := "Zdjęcie 01.JPG"
					src, dir := filepath.Join(t.TempDir(), name), t.TempDir()
					markers := metadata(byte(o))
					data := bytes.Join([][]byte{base[:2], markers, base[2:]}, nil)
					if err := os.WriteFile(src, data, 0600); err != nil {
						t.Fatal(err)
					}
					frame := crop.Frame{Size: image.Pt(101, 73), MCU: mcu, Orientation: o}
					raw := image.Rect(16, 16, 97, 70)
					box := frame.Display(raw)
					plan, err := Prepare(src, "10x15", "auto", box)
					if err != nil || plan.Raw != raw || plan.Display != box || plan.Source.Frame != frame || plan.Source.Progressive != prog {
						t.Fatal(plan.Raw, plan.Source, err)
					}
					if err := plan.Export(t.Context(), path, dir); err != nil {
						t.Fatal(err)
					}
					dst := filepath.Join(dir, name)
					result, err := os.ReadFile(dst)
					if err != nil || !bytes.Contains(result, markers) {
						t.Fatal("markers", err)
					}
					h, err := jpeg.Inspect(result)
					if err != nil || h.DisplaySize() != box.Size() || h.Orientation != o {
						t.Fatal(h, err)
					}
					run(t, nil, oracle, src, dst, strconv.Itoa(raw.Min.X), strconv.Itoa(raw.Min.Y))
					if o == 1 {
						// A deliberately wrong offset must fail the block comparison.
						err := exec.CommandContext(t.Context(), oracle, src, dst, "0", "0").Run()
						if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 6 {
							t.Fatalf("negative control: %v", err)
						}
					}
					after, err := os.ReadFile(src)
					if err != nil || sha256.Sum256(after) != sha256.Sum256(data) {
						t.Fatal("source changed", err)
					}
				})
			}
		}
	}
}

func TestRounding(t *testing.T) {
	data := fixture(t, "2x2", false)
	for spec, want := range map[string]image.Point{"80x53+17+17": image.Pt(81, 54), "85x57+16+16": image.Pt(85, 57)} {
		info, err := jpeg.Inspect(run(t, data, "jpegtran", "-crop", spec))
		if err != nil || info.Size != want {
			t.Fatal(spec, info, err)
		}
	}
}

func TestPrivateExport(t *testing.T) {
	path, err := exec.LookPath("jpegtran")
	if err != nil {
		t.Fatal(err)
	}
	oracle := buildDCTOracle(t)
	opts := jpeg.Options{StripMetadata: true}
	inverse := [9][]string{2: {"-flip", "horizontal"}, 3: {"-rotate", "180"}, 4: {"-flip", "vertical"}, 5: {"-transpose"}, 6: {"-rotate", "270"}, 7: {"-transverse"}, 8: {"-rotate", "90"}}
	for _, sampling := range []string{"2x1", "2x2", "gray"} {
		base := fixture(t, sampling, true)
		for o := 1; o <= 8; o++ {
			t.Run(fmt.Sprintf("%s/%d", sampling, o), func(t *testing.T) {
				source := bytes.Join([][]byte{base[:2], metadata(byte(o)), []byte("\xff\xe2\x00\x06MPF\x00"), base[2:], []byte("private video\xff\xd9")}, nil)
				src := filepath.Join(t.TempDir(), "test.jpg")
				if err := os.WriteFile(src, source, 0600); err != nil {
					t.Fatal(err)
				}
				raw := image.Rect(16, 16, 96, 64)
				info, err := jpeg.Inspect(source)
				if err != nil {
					t.Fatal(err)
				}
				p := Plan{info, raw, info.Display(raw), source, src}
				dir := t.TempDir()
				if err := p.export(t.Context(), path, dir, opts); err != nil {
					t.Fatal(err)
				}
				out, err := os.ReadFile(filepath.Join(dir, "test.jpg"))
				if err != nil {
					t.Fatal(err)
				}
				icc := append([]byte("\xff\xe0\x00\x10JFIF\x00\x01\x01\x00\x00\x01\x00\x01\x00\x00"), profileMarker()...)
				if !bytes.HasPrefix(out[2:], icc) {
					t.Fatal("missing neutral JFIF or original ICC profile")
				}
				rest := out[2+len(icc):]
				if bytes.Index(rest, []byte{255, 217}) != len(rest)-2 {
					t.Fatal("trailing data")
				}
				for code := 0xe0; code <= 0xfe; code++ {
					if (code <= 0xef || code == 0xfe) && bytes.Contains(rest, []byte{255, byte(code)}) {
						t.Fatalf("marker %x", code)
					}
				}
				h, err := jpeg.Inspect(out)
				if err != nil || h.Orientation != 1 || h.Size != p.Display.Size() {
					t.Fatal(h, err)
				}
				if o != 1 {
					out = run(t, out, path, append([]string{"-perfect", "-copy", "none"}, inverse[o]...)...)
				}
				run(t, out, oracle, src, "-", "16", "16")
				after, err := os.ReadFile(src)
				if err != nil || !bytes.Equal(after, source) {
					t.Fatal("source changed")
				}
			})
		}
	}
}

func TestPrivateFit(t *testing.T) {
	path, err := exec.LookPath("jpegtran")
	if err != nil {
		t.Fatal(err)
	}
	base := fixture(t, "2x2", false)
	src := filepath.Join(t.TempDir(), "portrait.jpg")
	data := bytes.Join([][]byte{base[:2], metadata(6), base[2:]}, nil)
	if err := os.WriteFile(src, data, 0600); err != nil {
		t.Fatal(err)
	}
	p := Load(1, src)
	if !p.NeedsFit || p.FitScale <= 0 {
		t.Fatal(p)
	}
	opts := jpeg.Options{StripMetadata: true}
	if _, err := jpeg.CropWithOptions(t.Context(), path, data, p.raw, opts); err != jpeg.ErrPartial {
		t.Fatal(err)
	}
	if err := p.Mark("approved", false); err != nil {
		t.Fatal(err)
	}
	w, h := p.FitW, p.FitH
	if err := p.Edit(p.Format, p.Orientation, .5, .5, p.FitScale); err != nil || p.NeedsFit || p.Status != "new" || p.CW != w || p.CH != h {
		t.Fatal(p, err)
	}
	if _, err := NewPreview().Render(t.Context(), p, "proof", path, opts); err != nil {
		t.Fatal(err)
	}
}
