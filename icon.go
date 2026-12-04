package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"runtime"
)

// trayIcon draws an "i" in a ring: black on transparent for macOS to tint
// as a template image, blue elsewhere to show on light and dark taskbars.
func trayIcon() []byte {
	const (
		size = 32
		cx   = 16.0
		cy   = 16.0
	)
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	ink := color.NRGBA{R: 79, G: 124, B: 255, A: 255}
	if runtime.GOOS == "darwin" {
		ink = color.NRGBA{A: 255}
	}
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			fx, fy := float64(x)+0.5, float64(y)+0.5
			ring := coverage(1.15 - math.Abs(math.Hypot(fx-cx, fy-cy)-12.8))
			dot := coverage(1.7 - math.Hypot(fx-cx, fy-10.2))
			bar := coverage(1.2 - distToSegment(fx, fy, cx, 14.4, cx, 22.6))
			if a := math.Max(ring, math.Max(dot, bar)); a > 0 {
				c := ink
				c.A = uint8(math.Round(255 * math.Min(1, a)))
				img.SetNRGBA(x, y, c)
			}
		}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}

// coverage turns a signed distance into an antialiased opacity: 1 inside
// the shape, 0 outside, with a one-pixel edge.
func coverage(d float64) float64 {
	return math.Max(0, math.Min(1, d+0.5))
}

// distToSegment returns the distance from (px, py) to the segment a–b.
func distToSegment(px, py, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	t := ((px-ax)*dx + (py-ay)*dy) / (dx*dx + dy*dy)
	t = math.Max(0, math.Min(1, t))
	return math.Hypot(px-(ax+t*dx), py-(ay+t*dy))
}
