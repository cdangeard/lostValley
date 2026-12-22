package main

import (
	"image"
	"image/color"
	"math"
	"math/rand"
)

// ---------- art ----------

func drawMistTerrain(c canvas) {
	r := rand.New(rand.NewSource(707))
	c.fill(tMistForest, hex("#34493b"))
	c.speckle(tMistForest, r, 40, hex("#2c3f33"), hex("#3f5646"), hex("#5a5240"), hex("#7d8c88"))
}

// drawMistWisps draws soft banks of fog on a transparent 128 × 128 texture
// that wraps, for the client to drift over the wood.
func drawMistWisps(seed int) image.Image {
	const S, cells = 128, 2
	img := image.NewNRGBA(image.Rect(0, 0, S, S))
	for y := 0; y < S; y++ {
		for x := 0; x < S; x++ {
			fx, fy := float64(x)/S, float64(y)/S
			v := 0.0
			amp, total := 1.0, 0.0
			for o := 0; o < 3; o++ {
				n := cells << o
				v += amp * periodic(fx*float64(n), fy*float64(n*3/2), seed+o, n, n*3/2)
				total += amp
				amp *= 0.4
			}
			v /= total
			a := smooth(math.Max(0, math.Min(1, (v-0.3)/0.45)))
			img.SetNRGBA(x, y, color.NRGBA{0xe4, 0xea, 0xec, uint8(a * 210)})
		}
	}
	return img
}
