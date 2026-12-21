package main

import (
	"image"
	"math"
)

// beasts.png: the creatures, 32 × 32 frames facing right, feet at (16, 28).
// One row per species, in beastRows order.
const (
	beastW, beastH = 32, 32
	beastFoot      = 28

	beastIdle  = 0 // 2 frames
	beastWalk  = 2 // 4 frames
	beastAlt   = 6 // burrowed, or lying down
	beastCount = 7
)

var beastRows = []func(p *paint, pose int){
	drawRodent, drawCrow, drawBramble, drawBeetle, drawGoat, drawWolf, drawOwl,
}

func drawBeasts() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, beastW*beastCount, beastH*len(beastRows)))
	for i, draw := range beastRows {
		for pose := 0; pose < beastCount; pose++ {
			p := newPaint(beastW, beastH)
			draw(p, pose)
			blit(img, p.finish(0.85), pose*beastW, i*beastH)
		}
	}
	return img
}

// gait gives the breath, the bounce and the stride (-1..1) of a pose.
func gait(pose int) (breath, bounce, step float64) {
	switch {
	case pose == 1:
		return 1, 0, 0
	case pose >= beastWalk && pose < beastAlt:
		k := pose - beastWalk
		return 0, []float64{0, 1, 0, 1}[k], []float64{1, 0, -1, 0}[k]
	}
	return 0, 0, 0
}

func (p *paint) eye(x, y int, iris rgba) {
	p.dot(x, y, iris)
	p.dot(x, y+1, eyeInk)
}

// The root rodent: a round digger, big ears, a tail like a sprouting root.
func drawRodent(p *paint, pose int) {
	if pose == beastAlt { // only its mound shows
		p.ellipse(16, 26, 9, 4.5, rSoil)
		p.ellipse(13, 23.5, 4, 3, rSoil)
		p.ellipse(19, 24, 3.5, 2.5, rSoil)
		for _, d := range [][2]int{{8, 27}, {23, 27}, {15, 21}, {20, 22}, {11, 25}} {
			p.dot(d[0], d[1], rStone[2])
		}
		p.limb(20, 22, 0.8, 23, 17, 0.7, rLeaf)
		p.ellipse(24.5, 16.5, 1.8, 1.2, rLeaf)
		return
	}
	br, bo, st := gait(pose)
	p.limb(8, 24, 1.3, 3.5, 20-bo, 0.8, rWood)
	p.limb(3.5, 20-bo, 0.8, 4.5, 16.5, 0.7, rLeaf)
	p.ellipse(6, 15.5, 1.9, 1.3, rLeaf)
	p.ellipse(11-st, 27, 2.4, 1.4, rFur)
	p.ellipse(20+st, 27, 2.4, 1.4, rFur)
	p.ellipse(14, 22-bo+br*0.4, 7.6, 6-br*0.3, rFur)
	p.ellipse(18.5, 15.6-bo, 2.4, 2.8, rFur)
	p.ellipse(21, 20.5-bo, 5.2, 4.6, rFur)
	p.ellipse(22, 15.6-bo, 2.6, 3, rFur)
	p.ellipse(22.2, 16-bo, 1.3, 1.7, rPink)
	y := int(20 - bo)
	p.bar(22, y-1, 2, 2, eyeInk)
	p.dot(22, y-1, rWhite[4])
	p.dot(26, y+1, rRed[1])
	p.dot(24, y+4, rWhite[4])
	p.dot(24, y+5, rWhite[3])
}

// The thieving crow: hunched, wings beating as it goes, one gold eye.
func drawCrow(p *paint, pose int) {
	br, _, _ := gait(pose)
	fly := pose >= beastWalk && pose < beastAlt
	y := 20.0 - br*0.6
	if fly {
		y = 17
		beat := []float64{-7, -2, 5, 0}[pose-beastWalk]
		p.poly(rCrow, 0.25, [2]float64{12, y - 1}, [2]float64{18, y - 1}, [2]float64{13, y + beat*1.1}, [2]float64{7, y + beat*0.9 + 1})
		defer p.poly(rCrow, 0.62, [2]float64{11, y}, [2]float64{19, y}, [2]float64{12, y + beat*1.4}, [2]float64{4, y + beat*1.2 + 1})
	} else {
		p.bar(14, 26, 1, 3, rGold[0])
		p.bar(18, 26, 1, 3, rGold[0])
	}
	p.poly(rCrow, 0.3, [2]float64{10, y}, [2]float64{3, y + 4}, [2]float64{4, y + 7}, [2]float64{12, y + 5})
	p.ellipse(15, y+1.5, 6.4, 5, rCrow)
	p.ellipse(20.5, y-3.4, 4, 3.8, rCrow)
	p.poly(rGold, 0.55, [2]float64{23.6, y - 4.6}, [2]float64{29.4, y - 2.4}, [2]float64{23.6, y - 1.4})
	if !fly {
		p.poly(rCrow, 0.5, [2]float64{11, y - 1.5}, [2]float64{18, y}, [2]float64{14, y + 5}, [2]float64{6, y + 6})
	}
	p.eye(21, int(y)-5, rGold[3])
}

// The bramble: a walking knot of thorny canes around two ember eyes.
func drawBramble(p *paint, pose int) {
	br, bo, st := gait(pose)
	for i, x := range []float64{8, 13, 19, 24} { // root feet
		k := st * float64(1-2*(i%2))
		p.limb(16+(x-16)*0.6, 23, 1.6, x+k*1.4, 27.2-math.Max(0, k)*1.2, 1, rThorn)
	}
	p.ellipse(16, 18-bo+br*0.5, 9.5, 8.4-br*0.4, rBrambl)
	for i := 0; i < 7; i++ { // leaves in clumps
		a := float64(i)*0.9 + 0.3
		p.ellipse(16+math.Cos(a)*6, 16.5-bo+math.Sin(a)*4.6, 3.4, 2.8, rBrambl)
	}
	cane := func(x0, y0, x1, y1 float64) { p.limb(x0, y0-bo, 0.9, x1, y1-bo, 0.8, rThorn) }
	cane(6, 21, 8, 13)
	cane(8, 13, 14, 9)
	cane(14, 9, 19, 12)
	cane(19, 12, 25, 11)
	cane(25, 11, 27, 18)
	cane(7, 24, 13, 22.5)
	cane(13, 22.5, 25, 25)
	for _, t := range [][2]int{{6, 15}, {10, 8}, {16, 8}, {22, 8}, {27, 14}, {28, 21}, {4, 21}} {
		p.dot(t[0], t[1]-int(bo), rCream[3])
	}
	y := int(17 - bo)
	p.ellipse(18, float64(y)+0.8, 6, 3, rBrambl[:2])
	for _, x := range []int{14, 20} {
		p.bar(x, y, 2, 2, rAmber[3])
		p.dot(x+1, y+1, rAmber[1])
	}
}

// The pebble beetle: a river stone on legs.
func drawBeetle(p *paint, pose int) {
	br, bo, st := gait(pose)
	for i, x := range []float64{9, 14, 19} {
		k := st * float64(1-2*(i%2))
		p.limb(x+1, 23, 1.2, x+k*1.6, 27.4, 0.8, rIron)
	}
	p.ellipse(24, 21-bo, 3.8, 3.4, rIron)
	p.limb(26, 19-bo, 0.7, 29, 15-bo+br, 0.6, rIron)
	p.limb(24, 18-bo, 0.7, 25.5, 13.5-bo+br, 0.6, rIron)
	p.ellipse(14.5, 19-bo+br*0.3, 9.4, 7.6, rShell)
	p.shift(func(x, y int) float64 { // the split of the shell, and its rim
		fx, fy := float64(x)+0.5-14.5, float64(y)+0.5-(19-bo)
		if d := fx*fx/88 + fy*fy/58; d < 1 {
			if math.Abs(fx-2.2+0.12*fy*fy) < 0.6 {
				return -0.4
			}
			if d > 0.72 && fy > 0 {
				return -0.12
			}
		}
		return 0
	})
	for _, d := range [][2]int{{9, 15}, {12, 19}, {19, 17}, {8, 20}, {21, 21}} {
		p.dot(d[0], d[1]-int(bo), rShell[4])
	}
	p.bar(7, 22-int(bo), 3, 1, rLichen[2]) // a patch of moss
	p.dot(8, 21-int(bo), rLichen[3])
	p.eye(25, 20-int(bo), rRed[3])
}

func quadLegs(p *paint, xs [4]float64, top, st float64, ramp, hoof []rgba) {
	for i, x := range xs { // far legs first
		k := st * []float64{-1, 1, 1, -1}[i]
		p.limb(x, top, 1.7, x+k*2.2, beastFoot-1.8-math.Max(0, k)*1.2, 1.2, ramp)
		p.ellipse(x+k*2.2+0.3, beastFoot-1-math.Max(0, k)*1.2, 1.5, 1.1, hoof)
	}
}

// The lichen goat: shaggy cream wool, lichen growing on its back.
func drawGoat(p *paint, pose int) {
	br, bo, st := gait(pose)
	lie := 0.0
	if pose == beastAlt {
		lie = 4
	} else {
		quadLegs(p, [4]float64{10, 20, 8, 18}, 22, st, rCream, rHorn)
	}
	y := 18 - bo + lie
	p.ellipse(5, y-2+br*0.5, 2, 1.6, rCream)
	p.ellipse(13.5, y, 8.6, 6.2, rCream)
	for i := 0; i < 5; i++ { // locks of wool
		p.ellipse(7.5+float64(i)*3, y+3.6, 2, 2.4, rCream)
	}
	p.ellipse(10, y-4, 4.6, 2.6, rLichen)
	p.ellipse(15.5, y-4.6, 3.6, 2, rLichen)
	p.dot(9, int(y-7), rGold[3]) // tiny flowers in the lichen
	p.dot(15, int(y-7), rPink[3])
	hy := y - 5.5 + br*0.5
	p.limb(19.5, y-1, 3.4, 22, hy+1, 2.8, rCream)
	p.limb(22, hy-2.4, 1.3, 18.5, hy-6, 1.2, rHorn)
	p.limb(18.5, hy-6, 1.2, 15.6, hy-3.6, 0.8, rHorn)
	p.limb(22.5, hy, 3, 26, hy+2, 2, rCream)
	p.limb(20.5, hy, 1.2, 17.6, hy+1.6, 0.9, rCream) // the ear
	p.limb(25, hy+4, 1.1, 24.6, hy+6.5, 0.6, rCream) // the beard
	p.eye(23, int(hy)-1, rGold[2])
	p.dot(27, int(hy)+2, rPink[1])
}

// The bramble wolf: moss-grey fur, a mane of thorns, ember eyes.
func drawWolf(p *paint, pose int) {
	br, bo, st := gait(pose)
	if pose == beastAlt { // lying low, ears flat
		p.limb(7, 25, 2.2, 3, 22, 1.2, rWolf)
		p.ellipse(13, 23.5, 8.6, 4.4, rWolf)
		p.limb(18, 26.5, 1.5, 25, 26.8, 1.3, rWolf)
		p.ellipse(22, 22.5, 4, 3.2, rWolf)
		p.limb(24, 23.5, 2.2, 28, 24.8, 1.4, rWolf)
		p.limb(20.5, 20.5, 1.4, 17, 20, 0.7, rWolf)
		for _, d := range [][2]int{{9, 18}, {13, 18}, {16, 19}} {
			p.dot(d[0], d[1], rThorn[3])
		}
		p.bar(23, 22, 2, 1, eyeInk)
		p.dot(28, 24, eyeInk)
		return
	}
	quadLegs(p, [4]float64{9, 20, 7, 18}, 21, st, rWolf, rWolf[:3])
	y := 17.5 - bo
	p.limb(6, y, 2, 3, y+3-br, 2.6, rWolf)
	p.limb(3, y+3-br, 2.4, 1.6, y+7-br*1.5, 0.9, rWolf)
	p.ellipse(9.5, y+0.5, 5.4, 4.6, rWolf)
	p.ellipse(16.5, y-0.4, 6.4, 5.8, rWolf)
	hy := y - 5 + br*0.5
	p.poly(rWolf, 0.35, [2]float64{18.6, hy - 1}, [2]float64{18.4, hy - 6.6}, [2]float64{21.6, hy - 2.4})
	p.ellipse(21.5, hy+0.6, 4.2, 3.8, rWolf)
	p.limb(24, hy+1.8, 1.9, 29, hy+2.8, 1, rWolf)
	p.poly(rWolf, 0.7, [2]float64{20.6, hy - 1.8}, [2]float64{21.6, hy - 7}, [2]float64{24, hy - 2})
	for i, d := range [][2]float64{{7, y - 4}, {10.5, y - 5}, {14, y - 6.4}, {17, y - 7.4}} { // thorns
		p.limb(d[0]+1, d[1]+2, 1, d[0]-0.6, d[1]-1+float64(i%2), 0.6, rThorn)
	}
	p.dot(12, int(y)-3, rLeaf[2])
	p.dot(15, int(y)-4, rLeaf[3])
	p.eye(23, int(hy), rAmber[3])
	p.dot(29, int(hy)+2, eyeInk)
	p.bar(24, int(hy)+4, 4, 1, rWolf[0])
	p.dot(26, int(hy)+4, rWhite[4])
}

// The lantern owl: a round tawny owl whose chest glows.
func drawOwl(p *paint, pose int) {
	br, _, _ := gait(pose)
	fly := pose >= beastWalk && pose < beastAlt
	y := 18 + br*0.4
	wing := 0.0
	if fly {
		y = 15
		wing = []float64{-6, -1, 5, 0}[pose-beastWalk]
	} else {
		p.bar(13, 26, 2, 2, rGold[1])
		p.bar(18, 26, 2, 2, rGold[1])
	}
	for _, s := range []float64{-1, 1} {
		if fly {
			p.poly(rOwl, 0.5-0.12*s, [2]float64{16 + s*5, y - 3}, [2]float64{16 + s*14, y + wing}, [2]float64{16 + s*12, y + wing + 4}, [2]float64{16 + s*5, y + 4})
		} else {
			p.ellipse(16+s*7, y+1, 2.8, 6, rOwl)
		}
	}
	p.ellipse(16, y, 7.6, 8.2, rOwl)
	for _, s := range []float64{-1, 1} { // tufts
		p.poly(rOwl, 0.6, [2]float64{16 + s*2.6, y - 6.6}, [2]float64{16 + s*7.4, y - 10.6}, [2]float64{16 + s*6.6, y - 4})
	}
	p.ellipse(16, y+3.4, 4.8, 4.4, rGold)
	p.ellipse(16, y+3.4, 2.8, 2.6, rGold[3:])
	for _, s := range []float64{-1, 1} {
		p.ellipse(16+s*3.4, y-3, 3.3, 3.2, rCream)
	}
	iy := int(y) - 4
	for _, x := range []int{12, 18} {
		if pose == 1 { // a slow blink
			p.bar(x, iy+1, 2, 1, eyeInk)
			continue
		}
		p.bar(x, iy, 2, 3, eyeInk)
		p.dot(x, iy, rWhite[4])
	}
	p.bar(15, iy+3, 2, 2, rAmber[2])
}
