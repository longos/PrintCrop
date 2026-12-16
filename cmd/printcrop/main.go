package main

import (
	"context"
	"flag"
	"fmt"
	"image"
	"os"
	"os/exec"
	"os/signal"
	"printcrop/internal/app"
)

func run() error {
	format := flag.String("format", "10x15", "10x15, 13:18, 5:7, 3:4, 4:5, 1:1, 16:9, source")
	orientation := flag.String("orientation", "auto", "auto, portrait, landscape")
	out := flag.String("out", "", "existing output directory (omit for geometry only)")
	flag.Parse()
	if flag.NArg() != 1 {
		return fmt.Errorf("usage: printcrop [options] -- photo.jpg")
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	p, err := app.Prepare(flag.Arg(0), *format, *orientation, image.Rectangle{})
	if err != nil {
		return err
	}
	fmt.Printf("EXIF %d, iMCU %v, raw %v, display %v, output %dx%d\n", p.Source.Orientation, p.Source.MCU, p.Raw, p.Display, p.Display.Dx(), p.Display.Dy())
	if *out == "" {
		return nil
	}
	path, err := exec.LookPath("jpegtran")
	if err != nil {
		return err
	}
	return p.Export(ctx, path, *out)
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
