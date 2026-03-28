// cmd/convert converts SVG assets to PNG for use with Ebitengine.
package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

type conversion struct {
	src    string
	dst    string
	width  int
	height int
}

func main() {
	conversions := []conversion{
		// Wolf positions
		{"assets/wolf_LeftUp.svg", "internal/assets/wolf_lu.png", 136, 140},
		{"assets/wolf_LeftDown.svg", "internal/assets/wolf_ld.png", 136, 140},
		{"assets/wolf_RightUp.svg", "internal/assets/wolf_ru.png", 136, 140},
		{"assets/wolf_RightDown.svg", "internal/assets/wolf_rd.png", 136, 140},
		// Egg
		{"assets/egg.svg", "internal/assets/egg.png", 14, 18},
		// Crashed egg
		{"assets/crashedEgg.svg", "internal/assets/crashed_egg.png", 48, 20},
		// Life indicator
		{"assets/life.svg", "internal/assets/life.png", 32, 38},
		// Chicken running frames
		{"assets/chickenRunning1.svg", "internal/assets/chicken1.png", 24, 22},
		{"assets/chickenRunning2.svg", "internal/assets/chicken2.png", 24, 22},
		{"assets/chickenRunning3.svg", "internal/assets/chicken3.png", 24, 22},
		{"assets/chickenRunning4.svg", "internal/assets/chicken4.png", 24, 22},
		// LCD background
		{"assets/background.svg", "internal/assets/lcd_bg.png", 510, 378},
	}

	for _, c := range conversions {
		if err := convertSVG(c.src, c.dst, c.width, c.height); err != nil {
			fmt.Fprintf(os.Stderr, "convert %s: %v\n", c.src, err)
			os.Exit(1)
		}
		fmt.Printf("converted %s → %s (%dx%d)\n", c.src, c.dst, c.width, c.height)
	}

	// Also copy the device casing PNG
	if err := copyFile("assets/game-pad-background-3.png", "internal/assets/casing.png"); err != nil {
		fmt.Fprintf(os.Stderr, "copy casing: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("copied casing PNG")
}

func convertSVG(src, dst string, w, h int) error {
	icon, err := oksvg.ReadIcon(src, oksvg.WarnErrorMode)
	if err != nil {
		return err
	}

	icon.SetTarget(0, 0, float64(w), float64(h))
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	scanner := rasterx.NewScannerGV(w, h, img, img.Bounds())
	raster := rasterx.NewDasher(w, h, scanner)
	icon.Draw(raster, 1.0)

	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	f, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0o644)
}
