package jpeg

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"os/exec"
	"path/filepath"
	"slices"

	"printcrop/internal/crop"
)

const neutralJFIF = "\xff\xe0\x00\x10JFIF\x00\x01\x01\x00\x00\x01\x00\x01\x00\x00"

const MaxBytes = 64 << 20

var slot = make(chan struct{}, 1)

type boundedBuffer struct{ buf bytes.Buffer }

func (b *boundedBuffer) Write(p []byte) (int, error) {
	if len(p) > MaxBytes-b.buf.Len() {
		return 0, errors.New("output exceeds JPEG size limit")
	}
	return b.buf.Write(p)
}

// Crop validates the actual output against the requested raw rectangle.
// The caller supplies a trusted absolute executable path.
func Crop(ctx context.Context, binary string, source []byte, r image.Rectangle) ([]byte, error) {
	return CropWithOptions(ctx, binary, source, r, Options{})
}

type Options struct{ StripMetadata bool }

func CropWithOptions(ctx context.Context, binary string, source []byte, r image.Rectangle, opts Options) ([]byte, error) {
	if !filepath.IsAbs(binary) || len(source) > MaxBytes {
		return nil, errors.New("invalid engine path or input too large")
	}
	select {
	case slot <- struct{}{}:
		defer func() { <-slot }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	input, target := source, image.Point{}
	if !opts.StripMetadata {
		input, target = bytes.Clone(source), r.Size()
	}
	h, err := parse(input, target)
	if err != nil {
		return nil, err
	}
	if !h.Accepts(r) || h.Size.X*h.Size.Y > 64_000_000 {
		return nil, errors.New("invalid crop or image exceeds pixel limit")
	}
	if h.mpfBase != 0 {
		result, err := cropMPF(ctx, binary, input, h, r, opts.StripMetadata)
		if opts.StripMetadata && (errors.Is(err, errMPFIndex) || errors.Is(err, errMPFLayout) ||
			errors.Is(err, errHDRMetadata) || errors.Is(err, errHDRGeometry) || errors.Is(err, errMotion) || errors.Is(err, errICC)) {
			return nil, errors.Join(err, errPrivateLayers)
		}
		return result, err
	}
	var trailer []byte
	if opts.StripMetadata {
		if err := validatePrivateLayers(h, input[h.end:]); err != nil {
			return nil, err
		}
		h.markers, err = privateMarkers(h.markers)
		if err != nil {
			return nil, errors.Join(err, errPrivateLayers)
		}
	} else {
		trailer = input[h.end:]
		if err := validateTrailer(trailer, h.markers); err != nil {
			return nil, err
		}
	}
	body, expected, err := cropStream(ctx, binary, input[:h.end], &h, r, opts.StripMetadata)
	if err != nil {
		return nil, err
	}
	result, err := assembleJPEG(body, h, expected, trailer)
	if err != nil {
		return nil, err
	}
	if err := validateTrailer(result[len(result)-len(trailer):], h.markers); err != nil {
		return nil, err
	}
	return result, nil
}

func cropStream(ctx context.Context, binary string, input []byte, h *header, r image.Rectangle, normalize bool) ([]byte, image.Point, error) {
	if normalize && !CanNormalize(h.Frame, r.Size()) {
		return nil, image.Point{}, ErrPartial
	}
	encoded, err := cropDCT(ctx, binary, input, r)
	if err != nil {
		return nil, image.Point{}, err
	}
	expected := r.Size()
	if normalize && h.Orientation != 1 {
		// Crop first. jpegtran otherwise interprets the crop in rotated coordinates.
		encoded, err = transform(ctx, binary, encoded, orientationArgs[h.Orientation]...)
		if err != nil {
			return nil, image.Point{}, err
		}
		expected = h.Display(r).Size()
		if h.Orientation >= 5 {
			for i, s := range h.Sampling {
				h.Sampling[i] = image.Pt(s.Y, s.X)
			}
		}
		h.Orientation = 1
	}
	body, err := jpegBody(encoded)
	if err != nil {
		return nil, image.Point{}, err
	}
	if normalize {
		// Keep the encoder's color signaling without source density or thumbnails.
		prefix := encoded[2 : len(encoded)-len(body)]
		var technical [][]byte
		for len(prefix) > 0 {
			n := int(be.Uint16(prefix[2:])) + 2
			m := prefix[:n]
			switch {
			case m[1] == 0xe0 && bytes.HasPrefix(m[4:], []byte("JFIF\x00")):
				technical = append(technical, []byte(neutralJFIF))
			case m[1] == 0xee && len(m) == 16 && bytes.HasPrefix(m[4:], []byte("Adobe")):
				technical = append(technical, m)
			}
			prefix = prefix[n:]
		}
		h.markers = append(technical, h.markers...)
	}
	return body, expected, nil
}

func cropDCT(ctx context.Context, binary string, input []byte, r image.Rectangle) ([]byte, error) {
	spec := fmt.Sprintf("%dx%d+%d+%d", r.Dx(), r.Dy(), r.Min.X, r.Min.Y)
	return transform(ctx, binary, input, "-crop", spec)
}

// jpegtran may synthesize JFIF or Adobe markers. Restore the selected source markers.
func jpegBody(encoded []byte) ([]byte, error) {
	if !bytes.HasPrefix(encoded, []byte{255, 216}) {
		return nil, invalid
	}
	tail := encoded[2:]
	for len(tail) >= 4 && tail[0] == 255 && (tail[1] == 0xe0 || tail[1] == 0xee) {
		n := int(be.Uint16(tail[2:])) + 2
		if n < 4 || n > len(tail) {
			return nil, invalid
		}
		tail = tail[n:]
	}
	return tail, nil
}

func jpegLength(body []byte, markers [][]byte) int {
	length := 2 + len(body)
	for _, m := range markers {
		length += len(m)
	}
	return length
}

func assembleJPEG(body []byte, h header, expected image.Point, trailer []byte) ([]byte, error) {
	length := jpegLength(body, h.markers)
	if length+len(trailer) > MaxBytes {
		return nil, invalid
	}
	result := make([]byte, 0, length+len(trailer))
	result = append(result, 255, 216)
	for _, m := range h.markers {
		result = append(result, m...)
	}
	result = append(result, body...)
	result = append(result, trailer...)
	got, err := parse(result, image.Point{})
	if err != nil {
		return nil, err
	}

	if got.end != length || got.Size != expected || got.Orientation != h.Orientation || !slices.Equal(got.Sampling, h.Sampling) || !slices.EqualFunc(got.markers, h.markers, bytes.Equal) {
		return nil, errors.New("unexpected JPEG dimensions, sampling or metadata")
	}
	if !bytes.Equal(result[got.end:], trailer) {
		return nil, errors.New("unexpected JPEG trailer contents")
	}
	return result, nil
}

var ErrPartial = errors.New("Kadr wymaga dopasowania do bezstratnego obrotu. Wybierz „Dopasuj kadr” i zatwierdź ponownie.")

var orientationArgs = [9][]string{
	2: {"-perfect", "-flip", "horizontal"}, 3: {"-perfect", "-rotate", "180"},
	4: {"-perfect", "-flip", "vertical"}, 5: {"-perfect", "-transpose"},
	6: {"-perfect", "-rotate", "90"}, 7: {"-perfect", "-transverse"}, 8: {"-perfect", "-rotate", "270"},
}

// Only reflected axes need complete iMCUs for a perfect transformation.
func CanNormalize(f crop.Frame, size image.Point) bool {
	switch f.Orientation {
	case 1, 5:
		return true
	case 2, 8:
		return size.X%f.MCU.X == 0
	case 4, 6:
		return size.Y%f.MCU.Y == 0
	case 3, 7:
		return size.X%f.MCU.X == 0 && size.Y%f.MCU.Y == 0
	}
	return false
}

func transform(ctx context.Context, binary string, input []byte, args ...string) ([]byte, error) {
	base := []string{"-strict", "-maxmemory", "262144", "-maxscans", "100", "-copy", "none"}
	cmd := exec.CommandContext(ctx, binary, append(base, args...)...)
	var out boundedBuffer
	cmd.Stdin = bytes.NewReader(input)
	cmd.Stdout = &out
	err := cmd.Run()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, fmt.Errorf("jpegtran failed: %w", err)
	}
	return out.buf.Bytes(), nil
}
