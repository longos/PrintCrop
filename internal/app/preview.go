package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	stdjpeg "image/jpeg"
	"printcrop/internal/crop"
	"printcrop/internal/jpeg"
)

type Preview struct {
	slot  chan struct{}
	cache map[[32]byte]string
	bytes int
}

func NewPreview() *Preview {
	return &Preview{slot: make(chan struct{}, 1), cache: make(map[[32]byte]string)}
}

// Render serializes full-image decoding. Only small thumbnails enter the cache.
func (v *Preview) Render(ctx context.Context, p Photo, mode, binary string, opts jpeg.Options) (string, error) {
	select {
	case v.slot <- struct{}{}:
		defer func() { <-v.slot }()
	case <-ctx.Done():
		return "", ctx.Err()
	}
	edge := 1600
	if mode == "grid" {
		if hit := v.cache[p.hash]; hit != "" {
			return hit, nil
		}
		edge = 480
	}
	plan, err := p.snapshot()
	if err != nil {
		return "", err
	}
	data := plan.input
	f := p.info.Frame
	if mode == "proof" {
		data, err = jpeg.CropWithOptions(ctx, binary, data, p.raw, opts)
		if err != nil {
			return "", err
		}
		f.Size = p.raw.Size()
		if opts.StripMetadata {
			f.Size = p.info.Display(p.raw).Size()
			f.Orientation = 1
		}
	}
	url, err := thumbnail(ctx, data, f, edge, 90)
	if err != nil {
		return "", err
	}
	if mode == "grid" {
		if v.bytes+len(url) > 32<<20 || len(v.cache) >= 128 {
			clear(v.cache)
			v.bytes = 0
		}
		v.cache[p.hash] = url
		v.bytes += len(url)
	}
	return url, nil
}

var decodeSlot = make(chan struct{}, 1)

func thumbnail(ctx context.Context, data []byte, f crop.Frame, edge, quality int) (string, error) {
	select {
	case decodeSlot <- struct{}{}:
		defer func() { <-decodeSlot }()
	case <-ctx.Done():
		return "", ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	src, err := stdjpeg.Decode(bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	size := f.DisplaySize()
	longest := max(size.X, size.Y, edge)
	w, h := max(1, size.X*edge/longest), max(1, size.Y*edge/longest)
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		for x := 0; x < w; x++ {
			at := f.RawPixel(image.Pt((2*x+1)*size.X/(2*w), (2*y+1)*size.Y/(2*h)))
			dst.Set(x, y, src.At(at.X, at.Y))
		}
	}
	var buf bytes.Buffer
	if err := stdjpeg.Encode(&buf, dst, &stdjpeg.Options{Quality: quality}); err != nil {
		return "", err
	}
	url := "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
	return url, ctx.Err()
}
