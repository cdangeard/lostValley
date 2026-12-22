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

// drawLanterns draws the lanternes des brumes: pale stems, caps that glow.
func drawLanterns(c canvas) {
	stem, glow, glowL := hex("#e6ecdf"), hex("#7fe0d4"), hex("#d4fff6")
	c.rect(fLanternSmall, 7, 12, 1, 3, stem)
	c.rect(fLanternSmall, 6, 11, 3, 1, glow)
	c.px(fLanternSmall, 7, 11, glowL)
	c.rect(fLanternSmall, 10, 13, 1, 2, stem)
	c.rect(fLanternSmall, 9, 12, 3, 1, glow)
	for _, l := range [][3]int{{5, 7, 3}, {11, 9, 2}, {8, 11, 2}} {
		x, y, w := l[0], l[1], l[2]
		c.rect(fLantern, x, y, 1, 15-y, stem)
		c.rect(fLantern, x-w+1, y-1, 2*w-1, 1, glow)
		c.rect(fLantern, x-w+2, y-2, 2*w-3, 1, glow)
		c.px(fLantern, x, y-2, glowL)
		c.px(fLantern, x-w+1, y, color.RGBA{0x7f, 0xe0, 0xd4, 0x90})
		c.px(fLantern, x+w-1, y, color.RGBA{0x7f, 0xe0, 0xd4, 0x90})
	}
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
