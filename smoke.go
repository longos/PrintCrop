//go:build desktop

package main

import (
	"bytes"
	"context"
	"image"
	stdjpeg "image/jpeg"
	"time"

	"printcrop/internal/jpeg"
)

func smokeJPEG(engine string) error {
	var source bytes.Buffer
	if err := stdjpeg.Encode(&source, image.NewGray(image.Rect(0, 0, 48, 36)), nil); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err := jpeg.Crop(ctx, engine, source.Bytes(), image.Rect(8, 8, 41, 30))
	return err
}
