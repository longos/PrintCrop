//go:build ignore

// Build the Finder icon at each macOS scale without external graphics tools.
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
)

func pixel(x, y float64) color.RGBA {
	dx, dy := max(0, math.Abs(x-50)-23), max(0, math.Abs(y-50)-23)
	if dx*dx+dy*dy > 18*18 {
		return color.RGBA{}
	}
	if x >= 29 && x <= 35 && y >= 20 && y <= 71 || y >= 65 && y <= 71 && x >= 29 && x <= 80 ||
		y >= 29 && y <= 35 && x >= 20 && x <= 71 || x >= 65 && x <= 71 && y >= 29 && y <= 80 {
		return color.RGBA{201, 255, 224, 255}
	}
	if math.Hypot(x-55, y-44) < 4.5 {
		return color.RGBA{255, 212, 133, 255}
	}
	if x > 38 && x < 62 && y < 62 && y > min(46+math.Abs(x-45)*1.25, 52+math.Abs(x-58)) {
		return color.RGBA{88, 221, 172, 255}
	}
	return color.RGBA{uint8(12 + 0.12*y), uint8(105 - .78*y), uint8(98 - .57*y), 255}
}

func main() {
	for _, size := range []int{16, 32, 128, 256, 512} {
		for scale := 1; scale <= 2; scale++ {
			n := size * scale
			img := image.NewRGBA(image.Rect(0, 0, n, n))
			for y := range n {
				for x := range n {
					var r, g, b, a int
					for i := range 4 {
						for j := range 4 {
							c := pixel((float64(4*x+i)+.5)*25/float64(n), (float64(4*y+j)+.5)*25/float64(n))
							r += int(c.R)
							g += int(c.G)
							b += int(c.B)
							a += int(c.A)
						}
					}
					img.SetRGBA(x, y, color.RGBA{uint8(r / 16), uint8(g / 16), uint8(b / 16), uint8(a / 16)})
				}
			}
			suffix := ""
			if scale == 2 {
				suffix = "@2x"
			}
			f, err := os.Create(fmt.Sprintf("%s/icon_%dx%d%s.png", os.Args[1], size, size, suffix))
			if err != nil {
				log.Fatal(err)
			}
			if err := png.Encode(f, img); err != nil {
				log.Fatal(err)
			}
			if err := f.Close(); err != nil {
				log.Fatal(err)
			}
		}
	}
}
