package crop

import (
	"image"
	"testing"
)

func TestOrientation(t *testing.T) {
	raw := image.Rect(16, 8, 46, 28)
	for i, want := range []image.Rectangle{
		image.Rect(16, 8, 46, 28), image.Rect(55, 8, 85, 28), image.Rect(55, 45, 85, 65), image.Rect(16, 45, 46, 65),
		image.Rect(8, 16, 28, 46), image.Rect(45, 16, 65, 46), image.Rect(45, 55, 65, 85), image.Rect(8, 55, 28, 85),
	} {
		f := Frame{image.Pt(101, 73), image.Pt(16, 8), i + 1}
		got, err := f.Fit(want.Size(), want)
		if err != nil || got != raw || f.Display(raw) != want {
			t.Fatalf("%d: %v %v %v", i+1, got, f.Display(raw), err)
		}
	}
}

func TestFit(t *testing.T) {
	f := Frame{image.Pt(101, 73), image.Pt(16, 16), 1}
	for _, tc := range []struct{ box, want image.Rectangle }{
		{image.Rectangle{}, image.Rect(0, 0, 99, 66)},
		{image.Rect(70, 53, 101, 73), image.Rect(64, 48, 94, 68)},
		{image.Rect(9, 8, 39, 28), image.Rect(16, 16, 46, 36)},
	} {
		got, err := f.Fit(image.Pt(15, 10), tc.box)
		if err != nil || got != tc.want {
			t.Fatal(got, err)
		}
	}
	for _, p := range []image.Point{{X: 13, Y: 18}, {X: 5, Y: 7}, {X: 3, Y: 4}, {X: 4, Y: 5}, {X: 1, Y: 1}, {X: 16, Y: 9}, f.Size} {
		got, err := f.Fit(p, image.Rectangle{})
		if err != nil || !f.Accepts(got) || got.Dx()*p.Y != got.Dy()*p.X {
			t.Fatal(p, got, err)
		}
	}
	if _, err := f.Fit(image.Pt(3, 2), image.Rect(0, 0, 2, 2)); err != ErrRatio {
		t.Fatal(err)
	}
	if f.Accepts(image.Rect(1, 0, 4, 2)) || f.Accepts(image.Rect(0, 0, 102, 2)) {
		t.Fatal("invalid rectangle accepted")
	}
}

func TestPreviewPixels(t *testing.T) {
	for orientation := 1; orientation <= 8; orientation++ {
		f := Frame{image.Pt(101, 73), image.Pt(16, 8), orientation}
		r := image.Rect(16, 8, 97, 62)
		view := f.Display(r)
		cropped := f
		cropped.Size = r.Size()
		for y := 0; y < view.Dy(); y++ {
			for x := 0; x < view.Dx(); x++ {
				offset := image.Pt(x, y)
				if f.RawPixel(view.Min.Add(offset)) != r.Min.Add(cropped.RawPixel(offset)) {
					t.Fatal(orientation, offset)
				}
			}
		}
	}
}
