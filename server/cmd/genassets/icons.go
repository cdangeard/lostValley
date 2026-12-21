package main

import (
	"image"
	"image/color"
	"math"
)

// drawIcons redraws the frames of entities.png as small pictures of the big
// sprites. The interface cuts its icons from them; the valley itself is drawn
// with people, beasts, things and buildings.
func drawIcons(dst *image.RGBA) {
	put := func(f int, src *image.NRGBA) {
		for y := 0; y < tile; y++ {
			for x := 0; x < tile; x++ {
				dst.Set(f*tile+x, y, src.At(src.Bounds().Min.X+x, src.Bounds().Min.Y+y))
			}
		}
	}
	for f := 0; f < entityCount; f++ {
		put(f, fit(drawThing(f), tile, tile))
	}
	for i, f := range []int{fPlayerDown, fBram, fYsolde, fPimprenelle} {
		face := drawPerson(looks()[i], "down", poseIdle)
		top := 4
		if looks()[i].small > 0 {
			top = 2
		}
		put(f, face.SubImage(image.Rect(4, top, 4+tile, top+tile)).(*image.NRGBA))
	}
	put(fPlayerLeft, mirrored(fit(drawPerson(looks()[0], "side", poseIdle), tile, tile)))
	put(fPlayerRight, fit(drawPerson(looks()[0], "side", poseIdle), tile, tile))
	put(fPlayerUp, fit(drawPerson(looks()[0], "up", poseIdle), tile, tile))
	beast := func(row, pose int) *image.NRGBA {
		p := newPaint(beastW, beastH)
		beastRows[row](p, pose)
		return fit(p.finish(0.85), tile, tile)
	}
	for i, f := range []int{fRodent, fCrow, fBramble, fBeetle, fGoat, fWolf, fOwl} {
		put(f, beast(i, beastIdle))
	}
	put(fRodentMound, beast(0, beastAlt))
	put(fWolfDown, beast(5, beastAlt))
	// Wide buildings: one frame per tile of the footprint, row by row.
	split := func(house, w, h int, frames ...int) {
		img := fit(drawHouse(house), w*tile, h*tile)
		for i, f := range frames {
			x, y := i%w*tile, i/w*tile
			put(f, img.SubImage(image.Rect(x, y, x+tile, y+tile)).(*image.NRGBA))
		}
	}
	split(bAtelier, 2, 2, fWorkshop, fWorkshopTR, fWorkshopBL, fWorkshopBR)
	split(bSechoir, 2, 1, fRackL, fRackR)
	split(bEnclos, 2, 2, fPenTL, fPenTR, fPenBL, fPenBR)
}

func mirrored(src *image.NRGBA) *image.NRGBA {
	b := src.Bounds()
	out := image.NewNRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			out.SetNRGBA(b.Max.X-1-(x-b.Min.X), y, src.NRGBAAt(x, y))
		}
	}
	return out
}

// fit crops a sprite to what is drawn and settles it at the bottom of a
// w × h box, shrinking it when it is bigger.
func fit(src *image.NRGBA, w, h int) *image.NRGBA {
	b := src.Bounds()
	box := image.Rectangle{Min: b.Max, Max: b.Min}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if src.NRGBAAt(x, y).A > 0 {
				box.Min.X, box.Min.Y = min(box.Min.X, x), min(box.Min.Y, y)
				box.Max.X, box.Max.Y = max(box.Max.X, x+1), max(box.Max.Y, y+1)
			}
		}
	}
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	if box.Empty() {
		return out
	}
	k := max(1, float64(box.Dx())/float64(w), float64(box.Dy())/float64(h))
	dw, dh := int(math.Round(float64(box.Dx())/k)), int(math.Round(float64(box.Dy())/k))
	ox, oy := (w-dw)/2, h-dh
	for y := 0; y < dh; y++ {
		for x := 0; x < dw; x++ {
			// The average of what falls in this pixel.
			var r, g, bl, n, all float64
			x0, x1 := float64(box.Min.X)+float64(x)*k, float64(box.Min.X)+float64(x+1)*k
			y0, y1 := float64(box.Min.Y)+float64(y)*k, float64(box.Min.Y)+float64(y+1)*k
			for sy := int(y0); float64(sy) < y1; sy++ {
				for sx := int(x0); float64(sx) < x1; sx++ {
					a := (min(x1, float64(sx+1)) - max(x0, float64(sx))) * (min(y1, float64(sy+1)) - max(y0, float64(sy)))
					all += a
					if c := src.NRGBAAt(sx, sy); c.A > 0 {
						r, g, bl, n = r+float64(c.R)*a, g+float64(c.G)*a, bl+float64(c.B)*a, n+a
					}
				}
			}
			if n > all*0.45 {
				out.SetNRGBA(ox+x, oy+y, color.NRGBA{uint8(r / n), uint8(g / n), uint8(bl / n), 255})
			}
		}
	}
	return out
}
