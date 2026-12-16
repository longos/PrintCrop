package app

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"image"
	"math"
	"os"
	"path/filepath"
	"printcrop/internal/crop"
	"printcrop/internal/filesystem"
	"printcrop/internal/jpeg"
	"slices"
	"strings"
)

const Limit = 10000

func natural(a, b string) int {
	a, b = strings.ToLower(filepath.Base(a)), strings.ToLower(filepath.Base(b))
	digit := func(c byte) bool { return c >= '0' && c <= '9' }
	number := func(s string) (string, string) {
		i := 0
		for i < len(s) && digit(s[i]) {
			i++
		}
		return strings.TrimLeft(s[:i], "0"), s[i:]
	}
	for len(a) > 0 && len(b) > 0 {
		if digit(a[0]) && digit(b[0]) {
			x, ar := number(a)
			y, br := number(b)
			if len(x) != len(y) {
				return len(x) - len(y)
			}
			if x != y {
				return strings.Compare(x, y)
			}
			a, b = ar, br
		} else if a[0] != b[0] {
			return int(a[0]) - int(b[0])
		} else {
			a, b = a[1:], b[1:]
		}
	}
	return len(a) - len(b)
}

func List(paths []string) ([]string, error) {
	var out []string
	seen := map[string]bool{}
	add := func(path string) error {
		ext := strings.ToLower(filepath.Ext(path))
		if (ext == ".jpg" || ext == ".jpeg") && !seen[path] {
			if len(out) >= Limit {
				return fmt.Errorf("Maksymalnie %d zdjęć w jednej serii", Limit)
			}
			seen[path] = true
			out = append(out, path)
		}
		return nil
	}
	for _, p := range paths {
		info, err := os.Stat(p)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			if err := add(p); err != nil {
				return nil, err
			}
			continue
		}
		files, err := os.ReadDir(p)
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			if f.Type().IsRegular() {
				if err := add(filepath.Join(p, f.Name())); err != nil {
					return nil, err
				}
			}
		}
	}
	slices.SortStableFunc(out, natural)
	if len(out) == 0 {
		return nil, errors.New("Brak plików JPG lub JPEG")
	}
	return out, nil
}

type Photo struct {
	ID                                       int
	Name, Format, Orientation, Status, Error string
	W, H, X, Y, CW, CH                       int
	StepX, StepY                             int
	Scale                                    float64
	NeedsFit                                 bool
	FitScale                                 float64
	FitW, FitH                               int
	Deviation                                float64
	path                                     string
	hash                                     [32]byte
	info                                     jpeg.Info
	raw                                      image.Rectangle
}

func Load(id int, path string) Photo {
	p := Photo{ID: id, Name: filepath.Base(path), path: path, Status: "new"}
	data, err := filesystem.Read(path, jpeg.MaxBytes)
	if err == nil {
		p.info, err = jpeg.Inspect(data)
	}
	if err != nil {
		p.Error = err.Error()
		return p
	}
	size := p.info.DisplaySize()
	if size.X*size.Y > 64_000_000 {
		p.Error = "Zdjęcie przekracza 64 Mpx"
		return p
	}
	p.hash = sha256.Sum256(data)
	p.W, p.H = size.X, size.Y
	p.StepX, p.StepY = p.info.MCU.X, p.info.MCU.Y
	if p.info.Orientation >= 5 {
		p.StepX, p.StepY = p.StepY, p.StepX
	}
	if err = p.Edit("10x15", "auto", .5, .5, 1); err != nil {
		p.Error = err.Error()
	}
	return p
}

func (p Photo) snapshot() (Plan, error) {
	data, err := filesystem.Read(p.path, jpeg.MaxBytes)
	if err != nil {
		return Plan{}, err
	}
	if sha256.Sum256(data) != p.hash {
		return Plan{}, errors.New("Źródło zmieniło się od importu. Wczytaj ponownie.")
	}
	return Plan{p.info, p.raw, p.info.Display(p.raw), data, p.path}, nil
}

// Edit accepts a normalized center and a fraction of the maximum exact crop.
func (p *Photo) Edit(format, orientation string, cx, cy, scale float64) error {
	size := p.info.DisplaySize()
	ratio, err := Ratio(size, format, orientation)
	if err != nil {
		return err
	}
	full, err := p.info.Fit(ratio, image.Rectangle{})
	deviation := 0.0
	if errors.Is(err, crop.ErrRatio) {
		// The reduced unit cannot fit. Offer the nearest integer dimensions.
		factor := math.Min(float64(size.X)/float64(ratio.X), float64(size.Y)/float64(ratio.Y))
		approx := image.Pt(max(1, int(math.Round(float64(ratio.X)*factor))), max(1, int(math.Round(float64(ratio.Y)*factor))))
		deviation = 100 * (float64(approx.X*ratio.Y)/float64(approx.Y*ratio.X) - 1)
		ratio = approx
		full, err = p.info.Fit(ratio, image.Rectangle{})
	}
	if err != nil {
		return err
	}
	extent := p.info.Display(full).Size()
	gcd := func(x, y int) int {
		for y > 0 {
			x, y = y, x%y
		}
		return x
	}
	units := gcd(extent.X, extent.Y)
	n := max(1, min(units, int(math.Round(scale*float64(units)))))
	dim := extent.Div(units).Mul(n)
	origin := func(c float64, length, width int) int {
		return max(0, min(length-width, int(math.Round(c*float64(length)-float64(width)/2))))
	}
	start := image.Pt(origin(cx, p.W, dim.X), origin(cy, p.H, dim.Y))
	raw, err := p.info.Fit(ratio, image.Rectangle{Min: start, Max: start.Add(dim)})
	if err != nil {
		return err
	}
	if raw != p.raw || p.Format != format || p.Orientation != orientation {
		p.Status = "new"
	}
	p.NeedsFit = !jpeg.CanNormalize(p.info.Frame, raw.Size())
	p.FitScale, p.FitW, p.FitH = 0, 0, 0
	if p.NeedsFit {
		// Prefer a smaller exact crop. Offer the smallest larger one only if necessary.
		unit := raw.Size().Div(n)
		for k := 1; k <= units; k++ {
			if !jpeg.CanNormalize(p.info.Frame, unit.Mul(k)) {
				continue
			}
			steps := max(1, n/k) * k
			p.FitScale = float64(steps) / float64(units)
			fit := extent.Div(units).Mul(steps)
			p.FitW, p.FitH = fit.X, fit.Y
			break
		}
	}
	p.raw = raw
	p.Format = format
	p.Orientation = orientation
	p.Scale = float64(n) / float64(units)
	p.Deviation = deviation
	r := p.info.Display(raw)
	p.X, p.Y, p.CW, p.CH = r.Min.X, r.Min.Y, r.Dx(), r.Dy()
	return nil
}

func (p *Photo) Mark(status string, acceptDeviation bool) error {
	if p.Error != "" {
		return errors.New(p.Error)
	}
	switch status {
	case "approved":
		if p.Deviation != 0 && !acceptDeviation {
			return errors.New("Potwierdź odstępstwo proporcji")
		}
	case "new", "skipped":
	default:
		return errors.New("Nieznany status")
	}
	p.Status = status
	return nil
}
