package main

import (
	"image"
	"math"
)

// buildings.png: the buildings wider than a tile, 48 × 64 frames, the bottom
// left corner of their footprint at (8, 60).
const (
	houseImgW, houseImgH = 48, 64
	houseImgX, houseFoot = 8, 60
)

const (
	bAtelier = iota
	bSechoir
	bEnclos      // the pen's ground and back rails
	bEnclosFront // its front rail, drawn over the animals
	houseCount
)

func drawHouses() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, houseImgW*houseCount, houseImgH))
	for f := 0; f < houseCount; f++ {
		blit(img, drawHouse(f), f*houseImgW, 0)
	}
	return img
}

func drawHouse(f int) *image.NRGBA {
	p := newPaint(houseImgW, houseImgH)
	const foot = float64(houseFoot)
	rail := func(x0, x1, y float64) {
		p.box(x0, y, x1-x0, 2, 0.8, 0.35, rWood)
	}
	post := func(x, y, h float64) {
		p.box(x-1.5, y-h, 3, h, 0.7, 0.35, rWood)
		p.box(x-1.5, y-h-1, 3, 1.2, 0.98, 0, rWood)
	}
	switch f {
	case bAtelier:
		// Timbered front: plaster between dark beams, on a stone footing.
		p.box(10, foot-21, 28, 21, 0.86, 0.3, rCream)
		p.shift(func(x, y int) float64 {
			return 0.1*(vnoise(float64(x)/3, float64(y)/2, 4, 0)-0.5) - 0.006*float64(x-10)
		})
		p.box(10, foot-4, 28, 4, 0.62, 0.2, rStone)
		for x := 12; x < 38; x += 5 {
			p.bar(x, houseFoot-4, 1, 4, rStone[1])
		}
		for _, x := range []float64{10, 36} {
			p.box(x, foot-21, 2, 21, 0.45, 0.2, rWood)
		}
		p.box(10, foot-13, 28, 1.6, 0.42, 0, rWood)
		// The wide door, a lantern beside it, a window with a warm light.
		p.shape(rLeathr, func(x, y float64) (float64, bool) {
			nx := (x - 18.5) / 5.5
			return 0.62 - 0.22*math.Mod(math.Floor(x), 2) - 0.1*nx, math.Abs(nx) <= 1 && y > foot-15+3*nx*nx && y < foot
		})
		p.bar(13, houseFoot-10, 11, 1, rIron[2])
		p.bar(13, houseFoot-4, 11, 1, rIron[2])
		p.dot(22, houseFoot-7, rGold[3])
		p.bar(27, houseFoot-12, 8, 7, rWood[1])
		p.bar(28, houseFoot-11, 6, 5, rAmber[3])
		p.bar(28, houseFoot-11, 3, 2, rAmber[4])
		p.bar(31, houseFoot-11, 1, 5, rWood[1])
		p.bar(28, houseFoot-9, 6, 1, rWood[1])
		p.bar(26, houseFoot-5, 10, 1, rWood[4])
		for i, c := range []rgba{rRed[3], rGold[3], rPink[3], rRed[3]} {
			p.dot(28+i*2, houseFoot-6, c)
			p.dot(27+i*2, houseFoot-6, rLeaf[2])
		}
		// The roof: rows of tiles, a sagging ridge, moss, a chimney.
		p.box(30, foot-45, 5, 9, 0.6, 0.2, rStone)
		p.box(29, foot-46, 7, 2, 0.85, 0, rStone)
		p.shape(rRoof, func(x, y float64) (float64, bool) {
			nx := (x - 24) / 18
			ridge := foot - 40 + 2.2*(1-nx*nx)*0.8 + 1.6*nx*nx
			eave := foot - 17.5 + 1.6*nx*nx
			half := 13.5 + 4.5*(y-ridge)/(eave-ridge)
			row := math.Floor((y - ridge) / 4)
			col := math.Floor((x + row*2.5) / 5)
			v := 0.8 - 0.32*(y-ridge)/(eave-ridge) - 0.12*nx + 0.16*(hashF(int(col), int(row), 8)-0.5)
			ry := math.Mod(y-ridge, 4)
			if ry > 3 {
				v -= 0.26
			}
			if math.Mod(x+row*2.5, 5) < 1 && ry > 1 {
				v -= 0.12
			}
			return v, y > ridge && y < eave && math.Abs(x-24) < half
		})
		for i := 0; i < 34; i++ {
			x, y := 8+int(hashU(i, 1, 3)%14), houseFoot-24+int(hashU(i, 2, 3)%6)
			if p.set[y*p.w+x] && (x+y)%3 > 0 {
				p.dot(x, y, rLichen[1+int(hashU(i, 3, 3)%3)])
			}
		}
		// The sign over the door: a hammer.
		p.bar(15, houseFoot-23, 8, 6, rWood[4])
		p.bar(17, houseFoot-22, 4, 2, rStone[2])
		p.bar(18, houseFoot-20, 1, 3, rWood[1])
		return p.finish(0.85)
	case bSechoir:
		p.poly(rStraw, 0.8, [2]float64{24, foot - 32}, [2]float64{43, foot - 24}, [2]float64{42, foot - 21}, [2]float64{24, foot - 27}, [2]float64{6, foot - 21}, [2]float64{5, foot - 24})
		p.foliage(7, 3.4, 0.2)
		post(11, foot, 24)
		post(37, foot, 24)
		rail(11, 37, foot-19)
		rail(11, 37, foot-10)
		for i, x := range []float64{15, 19, 23, 27, 31, 34} {
			r := [][]rgba{rLeaf, rRed, rLeafY, rPlum, rOrange, rLeaf}[i]
			p.leaf(x, foot-17, -1.2, 5.5, 1.7, r)
			p.leaf(x+0.5, foot-17, 1.4, 5, 1.5, r)
			if i%2 == 0 {
				p.leaf(x+1, foot-8, 0, 5, 1.6, [][]rgba{rStraw, rAmber, rStraw}[i/2])
			}
		}
	case bEnclos:
		p.shape(rStraw, func(x, y float64) (float64, bool) {
			d := vnoise(x/3, y/2, 17, 0)
			return 0.32 + 0.5*d, x > 9 && x < 39 && y > foot-30 && y < foot-1
		})
		rail(9, 39, foot-37)
		rail(9, 39, foot-32)
		for _, x := range []float64{9.5, 24, 38.5} {
			post(x, foot-28, 12)
		}
		p.box(8.6, foot-36, 2, 34, 0.7, 0.2, rWood)
		p.box(37.6, foot-36, 2, 34, 0.55, 0.2, rWood)
		// A trough, and a heap of hay.
		p.box(26, foot-27, 9, 5, 0.6, 0.3, rWood)
		p.box(27, foot-27, 7, 2, 0.8, 0.2, rBlue)
		p.ellipse(15, foot-24, 4.6, 3.6, rStraw)
	case bEnclosFront:
		rail(9, 39, foot-10)
		rail(9, 39, foot-5)
		for _, x := range []float64{9.5, 24, 38.5} {
			post(x, foot, 13)
		}
	}
	return p.finish(0.85)
}
