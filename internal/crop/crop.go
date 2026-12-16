// Package crop uses half-open pixel rectangles in raw and displayed coordinates.
package crop

import (
	"errors"
	"image"
)

type Frame struct {
	Size, MCU   image.Point
	Orientation int
}

var ErrRatio = errors.New("exact aspect ratio does not fit")

func (f Frame) valid() bool {
	return f.Size.X > 0 && f.Size.Y > 0 && f.Size.X <= 65535 && f.Size.Y <= 65535 &&
		f.MCU.X > 0 && f.MCU.Y > 0 && f.MCU.X <= 32 && f.MCU.Y <= 32 && f.Orientation >= 1 && f.Orientation <= 8
}

func swap(p image.Point) image.Point { return image.Pt(p.Y, p.X) }

func (f Frame) DisplaySize() image.Point {
	if f.Orientation >= 5 {
		return swap(f.Size)
	}
	return f.Size
}

// Reflection is in raw space, before transposition.
func (f Frame) reflect(r image.Rectangle) image.Rectangle {
	switch f.Orientation {
	case 2, 3, 7, 8:
		r.Min.X, r.Max.X = f.Size.X-r.Max.X, f.Size.X-r.Min.X
	}
	switch f.Orientation {
	case 3, 4, 6, 7:
		r.Min.Y, r.Max.Y = f.Size.Y-r.Max.Y, f.Size.Y-r.Min.Y
	}
	return r
}

func (f Frame) Display(raw image.Rectangle) image.Rectangle {
	r := f.reflect(raw)
	if f.Orientation >= 5 {
		r.Min, r.Max = swap(r.Min), swap(r.Max)
	}
	return r
}

func (f Frame) Accepts(r image.Rectangle) bool {
	return f.valid() && !r.Empty() && r.In(image.Rectangle{Max: f.Size}) &&
		r.Min.X%f.MCU.X == 0 && r.Min.Y%f.MCU.Y == 0
}

// Fit returns the largest exact crop within the requested display size.
// The zero request means the entire canvas. Only the raw origin is snapped.
func (f Frame) Fit(ratio image.Point, request image.Rectangle) (image.Rectangle, error) {
	if !f.valid() || ratio.X <= 0 || ratio.Y <= 0 {
		return image.Rectangle{}, errors.New("invalid frame or ratio")
	}
	size := f.DisplaySize()
	if request == (image.Rectangle{}) {
		request.Max = size
	}
	if request.Empty() || !request.In(image.Rectangle{Max: size}) {
		return image.Rectangle{}, errors.New("request outside image")
	}
	a, b := ratio.X, ratio.Y
	for b != 0 {
		a, b = b, a%b
	}
	unit := ratio.Div(a)
	scale := min(request.Dx()/unit.X, request.Dy()/unit.Y)
	if scale == 0 {
		return image.Rectangle{}, ErrRatio
	}
	extent := unit.Mul(scale)
	if f.Orientation >= 5 {
		request.Min, request.Max = swap(request.Min), swap(request.Max)
		extent = swap(extent)
	}
	center2 := f.reflect(request).Min.Add(f.reflect(request).Max)
	snap := func(center, length, limit, step int) int {
		return min((center-length+step)/(2*step), (limit-length)/step) * step
	}
	start := image.Pt(snap(center2.X, extent.X, f.Size.X, f.MCU.X), snap(center2.Y, extent.Y, f.Size.Y, f.MCU.Y))
	return image.Rectangle{Min: start, Max: start.Add(extent)}, nil
}

// RawPixel maps a displayed pixel to the original sample, including mirrors.
func (f Frame) RawPixel(p image.Point) image.Point {
	if f.Orientation >= 5 {
		p = swap(p)
	}
	return f.reflect(image.Rectangle{Min: p, Max: p.Add(image.Pt(1, 1))}).Min
}
