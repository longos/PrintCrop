package app

import (
	"context"
	"errors"
	"image"

	"printcrop/internal/filesystem"
	"printcrop/internal/jpeg"
)

type Plan struct {
	Source       jpeg.Info
	Raw, Display image.Rectangle
	input        []byte
	path         string
}

// Prepare keeps a single snapshot for preview and export.
func Prepare(path, format, orientation string, box image.Rectangle) (Plan, error) {
	input, err := filesystem.Read(path, jpeg.MaxBytes)
	if err != nil {
		return Plan{}, err
	}
	info, err := jpeg.Inspect(input)
	if err != nil {
		return Plan{}, err
	}
	ratio, err := Ratio(info.DisplaySize(), format, orientation)
	if err != nil {
		return Plan{}, err
	}
	raw, err := info.Fit(ratio, box)
	if err != nil {
		return Plan{}, err
	}
	return Plan{info, raw, info.Display(raw), input, path}, nil
}

func Ratio(size image.Point, format, orientation string) (image.Point, error) {
	ratio, ok := map[string]image.Point{
		"10x15": image.Pt(2, 3), "13:18": image.Pt(13, 18), "5:7": image.Pt(5, 7),
		"3:4": image.Pt(3, 4), "4:5": image.Pt(4, 5), "1:1": image.Pt(1, 1), "16:9": image.Pt(9, 16),
		"source": image.Pt(min(size.X, size.Y), max(size.X, size.Y)),
	}[format]
	if !ok {
		return image.Point{}, errors.New("unknown print format")
	}
	switch orientation {
	case "auto", "portrait", "landscape":
		if orientation == "landscape" || orientation == "auto" && size.X > size.Y {
			ratio = image.Pt(ratio.Y, ratio.X)
		}
	default:
		return image.Point{}, errors.New("invalid orientation")
	}
	return ratio, nil
}

func (p Plan) Export(ctx context.Context, binary, dir string) error {
	return p.export(ctx, binary, dir, jpeg.Options{})
}
func (p Plan) export(ctx context.Context, binary, dir string, opts jpeg.Options) error {
	if p.Source.Display(p.Raw) != p.Display {
		return errors.New("preview mismatch")
	}
	data, err := jpeg.CropWithOptions(ctx, binary, p.input, p.Raw, opts)
	if err != nil {
		return err
	}
	return filesystem.Publish(ctx, p.path, dir, data)
}
