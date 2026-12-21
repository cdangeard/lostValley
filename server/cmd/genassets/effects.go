package main

import (
	"image"
	"image/color"
)

// tools.png: the tools in hand, 24 × 24 frames, the grip at (4, 20), the
// head toward the upper right. The client swings them around the grip.
const toolSize = 24

func drawTools() *image.NRGBA {
	tools := []func(p *paint){
		func(p *paint) { // hache
			p.limb(4, 20, 1.1, 17, 7, 1, rWood)
			p.poly(rStone, 0.72, [2]float64{13, 7}, [2]float64{16, 3.4}, [2]float64{21, 3}, [2]float64{21, 9}, [2]float64{17, 11})
			p.limb(20.6, 3.6, 0.9, 20.8, 9, 0.9, rStone[3:])
		},
		func(p *paint) { // pioche
			p.limb(4, 20, 1.1, 17, 7, 1, rWood)
			p.limb(9.5, 4.6, 0.8, 16.5, 5.6, 1.9, rStone)
			p.limb(16.5, 5.6, 1.9, 19.6, 14, 0.8, rStone)
		},
		func(p *paint) { // faux
			p.limb(4, 20, 1, 18, 6, 0.9, rWood)
			p.limb(18, 5.6, 1.6, 11, 3.4, 1.4, rStone)
			p.limb(11, 3.4, 1.4, 4.4, 7.4, 0.6, rStone[2:])
		},
		func(p *paint) { // houe
			p.limb(4, 20, 1, 18, 6, 0.9, rWood)
			p.poly(rStone, 0.68, [2]float64{16, 3}, [2]float64{20.6, 7}, [2]float64{18, 13}, [2]float64{14.4, 10})
		},
		func(p *paint) { // arrosoir
			p.limb(7, 9, 1, 13, 6, 1, rBlue)
			p.limb(13, 6, 1, 15, 10, 1, rBlue)
			p.box(6, 10, 10, 9, 0.7, 0.3, rBlue)
			p.box(6, 10, 10, 1, 0.95, 0, rBlue)
			p.limb(15, 17, 1.2, 21, 10, 0.9, rBlue)
			p.limb(19.6, 9, 0.9, 22, 11, 0.9, rBlue[2:])
		},
	}
	img := image.NewNRGBA(image.Rect(0, 0, toolSize*len(tools), toolSize))
	for i, draw := range tools {
		p := newPaint(toolSize, toolSize)
		draw(p)
		blit(img, p.finish(0.85), i*toolSize, 0)
	}
	return img
}

// drawClouds draws the shadows of clouds, a 512 × 512 texture that wraps:
// broad shapes with one softer step at their edge.
func drawClouds(seed int) image.Image {
	const S = 512
	img := image.NewNRGBA(image.Rect(0, 0, S, S))
	for y := 0; y < S; y++ {
		for x := 0; x < S; x++ {
			fx, fy := float64(x)/S, float64(y)/S
			v := 0.0
			for o, n := range []int{3, 6, 12, 24} {
				v += periodic(fx*float64(n), fy*float64(n), seed+o, n, n) * []float64{0.52, 0.26, 0.14, 0.08}[o]
			}
			switch {
			case v > 0.6:
				img.SetNRGBA(x, y, color.NRGBA{0x18, 0x2c, 0x58, 255})
			case v > 0.565:
				img.SetNRGBA(x, y, color.NRGBA{0x18, 0x2c, 0x58, 140})
			}
		}
	}
	return img
}
