package main

import (
	"image"
	"math"
)

// things.png: everything that stands on one tile, 32 × 40 frames, foot at
// (16, 36). The first entityCount frames follow the entity frames one for
// one, then come the variants. Three pages: at rest, then leaning left and
// right in the wind.
//
// entities.png keeps small 16 × 16 pictures of the same things for the
// interface's icons.
const (
	thingW, thingH = 32, 40
	thingFoot      = 36
	thingCols      = 16
)

// Variants, after the entity frames.
const (
	vRock2 = entityCount + iota
	vRock3
	vRubble2
	vGrass2
	vGrass3
	vStump2
	vFlower2
	vFlower3
	vMush2
	vReed2
	vBush2
	thingCount
)

type blade struct{ x, h, lean float64 }

// blades draws curved leaves of grass rising from the foot line, back ones first.
func (p *paint) blades(ramp []rgba, foot float64, bl ...blade) {
	for i, b := range bl {
		v := 0.35 + 0.5*float64(i)/float64(len(bl))
		n := int(b.h * 2)
		for k := 0; k <= n; k++ {
			t := float64(k) / float64(n)
			x := b.x + b.lean*t*t
			y := foot - b.h*t
			w := 1.5 * (1 - t*0.75)
			p.shape(ramp, func(px, py float64) (float64, bool) {
				return v + 0.3*t, math.Abs(px-x) <= w/2+0.2 && math.Abs(py-y) <= 0.5
			})
		}
	}
}

func (p *paint) leaf(x, y, dx, dy, w float64, ramp []rgba) {
	p.limb(x, y, w*0.6, x+dx*0.55, y+dy*0.55, w, ramp)
	p.limb(x+dx*0.55, y+dy*0.55, w*0.9, x+dx, y+dy, 0.5, ramp)
}

// rock is a faceted boulder, planes cut by light.
func (p *paint) rock(cx, foot, rx, ry float64, seed int, ramp []rgba) {
	cy := foot - ry*0.92
	p.shape(ramp, func(x, y float64) (float64, bool) {
		nx, ny := (x-cx)/rx, (y-cy)/ry
		a := math.Atan2(ny, nx)
		r := math.Hypot(nx, ny)
		edge := 0.92 + 0.14*(vnoise(a*1.9+9, 3.5, seed, 0)-0.5)*2
		if y > foot-0.6 {
			return 0, false
		}
		// Facets: the light steps from plane to plane.
		d1, d2, qx, qy := worley(x, y, rx*0.85, seed+5)
		fx, fy := (qx-cx)/rx, (qy-cy)/ry
		v := lit(max(-0.95, min(0.95, fx*0.8)), max(-0.95, min(0.95, fy*0.8))) - 0.05
		if d2-d1 < 0.8 {
			v -= 0.14
		}
		if ny > 0.55 {
			v -= 0.18
		}
		return v, r <= edge
	})
}

func (p *paint) moss(seed int, n int) {
	for i := 0; i < n; i++ {
		x := int(hashU(i, 1, seed) % uint32(p.w))
		for y := 0; y < p.h; y++ {
			if p.set[y*p.w+x] {
				for k := 0; k <= int(hashU(i, 2, seed)%2); k++ {
					p.dot(x, y+k, rLichen[2+int(hashU(i, k, seed+1)%2)])
				}
				break
			}
		}
	}
}

func (p *paint) bloom(x, y int, petal []rgba, heart rgba) {
	p.dot(x, y-1, petal[4])
	p.dot(x-1, y, petal[3])
	p.dot(x+1, y, petal[3])
	p.dot(x, y+1, petal[2])
	p.dot(x, y, heart)
}

// drawThing draws one frame; edge is how strong its outline is.
func drawThing(f int) *image.NRGBA {
	p := newPaint(thingW, thingH)
	const cx, foot = 16.0, float64(thingFoot)
	edge := 0.85
	stalk := func(x, h, lean float64) { p.limb(x, foot-1, 0.7, x+lean, foot-1-h, 0.6, rLeaf[:3]) }

	switch f {
	case fStump, vStump2, fFirStump:
		p.limb(cx-7, foot-1.5, 1.6, cx-3, foot-4, 2.4, rWood[:4])
		p.limb(cx+7, foot-1.5, 1.6, cx+3, foot-4, 2.4, rWood[:4])
		p.shape(rWood[:4], func(x, y float64) (float64, bool) {
			nx := (x - cx) / 6.4
			return 0.75 - 0.45*nx - 0.14*math.Mod(math.Floor(x), 3), math.Abs(nx) <= 1 && y > foot-9 && y < foot-0.5-1.2*nx*nx
		})
		p.ellipse(cx, foot-9.5, 6.6, 3.4, rWood[3:])
		p.shift(func(x, y int) float64 {
			d := math.Hypot((float64(x)+0.5-cx)/6.6, (float64(y)+0.5-foot+9.5)/3.4)
			if d < 1 && (int(d*6)%2 == 1) {
				return -0.3
			}
			return 0
		})
		if f == vStump2 {
			p.moss(8, 7)
			p.ellipse(cx+6, foot-6, 2, 1.3, rRed)
		}
		if f == fFirStump {
			p.shift(func(x, y int) float64 { return -0.12 })
		}
	case fRock:
		p.rock(cx+5.5, foot, 5, 4.6, 21, rStone)
		p.rock(cx-1.5, foot, 8.6, 7.6, 22, rStone)
		p.moss(3, 6)
	case vRock2:
		p.rock(cx, foot, 9.6, 6.6, 31, rStone)
		p.rock(cx-6, foot, 3.6, 3, 32, rStone)
		p.moss(5, 5)
	case vRock3:
		p.rock(cx+1, foot, 7.4, 9.4, 45, rStone)
		p.rock(cx-5.5, foot, 4.2, 3.8, 42, rStone)
	case fRockSmall:
		p.rock(cx, foot-1, 5.4, 4.6, 51, rStone)
	case fRockPebbles, fRubble, vRubble2:
		n := map[int]int{fRockPebbles: 3, fRubble: 7, vRubble2: 6}[f]
		for i := 0; i < n; i++ {
			a := float64(i)*2.4 + float64(f)
			d := 1.5 + 1.1*float64(i)
			r := 1.4 + 1.3*hashF(i, f, 9)
			p.ellipse(cx+math.Cos(a)*d, foot-4+math.Sin(a)*d*0.45, r*1.2, r, rStone)
		}
	case fGrass:
		p.blades(rTall, foot, blade{11, 12, -4}, blade{20, 13, 4}, blade{14, 15, -1}, blade{18, 14, 2}, blade{9, 8, -4}, blade{22, 9, 4}, blade{16, 11, 1}, blade{13, 8, -2}, blade{19, 7, 2})
		edge = 0
	case vGrass2:
		p.blades(rTall, foot, blade{12, 14, -2}, blade{17, 16, 3}, blade{20, 11, 5}, blade{10, 9, -5}, blade{15, 12, -2}, blade{18, 9, 1}, blade{14, 7, -3})
		for _, d := range [][2]int{{10, 21}, {20, 20}} { // seed heads
			p.bar(d[0], d[1], 1, 3, rStraw[3])
			p.dot(d[0]+1, d[1]+1, rStraw[2])
		}
		edge = 0
	case vGrass3:
		p.blades(rTall, foot, blade{9, 11, -2}, blade{23, 12, 2}, blade{12, 13, 1}, blade{21, 10, -1}, blade{16, 14, 2}, blade{14, 9, -3}, blade{19, 9, 3}, blade{17, 6, 0})
		p.bloom(18, 21, rWhite, rGold[2])
		edge = 0
	case fGrassCut:
		p.blades(rTall, foot, blade{9, 3, -1}, blade{12, 4, 0}, blade{15, 3, 1}, blade{18, 4, 0}, blade{21, 3, 1}, blade{23, 2, 1})
		edge = 0
	case fGrassTuft:
		p.blades(rTall, foot, blade{12, 6, -3}, blade{19, 6, 3}, blade{14, 8, -1}, blade{17, 7, 1}, blade{16, 5, 0})
		edge = 0
	case fReed, vReed2:
		bl := []blade{{9, 16, -3}, {13, 21, -1}, {18, 19, 1}, {22, 16, 3}, {16, 14, 2}, {11, 10, -4}, {21, 9, 4}}
		heads := [][2]float64{{12.4, 13}, {19, 15}, {7.6, 18}}
		if f == vReed2 {
			bl = []blade{{10, 18, -1}, {15, 17, -2}, {20, 21, 2}, {23, 13, 3}, {13, 12, -3}, {18, 11, 1}}
			heads = [][2]float64{{21.5, 13}, {13.4, 17}}
		}
		p.blades(rReed, foot, bl...)
		for _, h := range heads {
			p.limb(h[0], h[1], 1.4, h[0]+0.3, h[1]+4.5, 1.4, rLeathr)
			p.dot(int(h[0]), int(h[1])-3, rReed[3])
		}
		edge = 0.8
	case fReedYoung:
		p.blades(rReed, foot, blade{11, 11, -2}, blade{15, 14, 0}, blade{20, 12, 2}, blade{17, 8, 1}, blade{13, 7, -2})
		edge = 0.8
	case fReedSeed:
		p.blades(rReed, foot, blade{13, 6, -1}, blade{16, 7, 0}, blade{19, 5, 1})
		edge = 0.8
	case fReedCut:
		p.blades(rReed, foot, blade{9, 3, 0}, blade{12, 4, 0}, blade{15, 3, 0}, blade{18, 4, 0}, blade{21, 3, 0})
		edge = 0.8
	case fBushSeed:
		stalk(cx, 5, 0)
		p.leaf(cx, foot-5, -5, -3, 1.8, rLeaf)
		p.leaf(cx, foot-5, 5, -4, 1.8, rLeaf)
		p.leaf(cx, foot-6, 0.5, -5, 1.8, rLeaf)
	case fBushBare, fBushBerries, vBush2:
		for _, b := range [][4]float64{{-6, 5, 4.4, 4.2}, {6, 5, 4.6, 4.2}, {0, 9.4, 6, 4.8}, {-3.4, 5, 5.2, 4.6}, {4, 5.4, 4.6, 4.4}} {
			p.ellipse(cx+b[0], foot-b[1], b[2], b[3], rLeaf)
		}
		p.foliage(int(77), 3.2, 0.3)
		if f != fBushBare {
			for _, d := range [][2]int{{9, 31}, {13, 26}, {18, 24}, {21, 30}, {15, 31}, {23, 33}, {11, 28}, {19, 28}} {
				c := rBerry
				if f == vBush2 {
					c = rRed
				}
				p.bar(d[0], d[1], 2, 2, c[2])
				p.dot(d[0], d[1], c[4])
				p.dot(d[0]+1, d[1]+1, c[1])
			}
		}
	case fMushSmall:
		p.toadstool(13, foot, 2.4, 2.2, rRed)
		p.toadstool(19, foot-1, 2, 1.8, rRed)
	case fMush, vMush2:
		c := rRed
		if f == vMush2 {
			c = rOrange
		}
		p.toadstool(20, foot-1.5, 3.6, 5, c)
		p.toadstool(13, foot-0.5, 5, 7.4, c)
		p.toadstool(19, foot, 2.4, 2.4, c)
	case fLanternSmall:
		p.toadstool(13, foot, 2.4, 3, rGlow)
		p.toadstool(19, foot-1, 2, 2, rGlow)
		edge = 0.8
	case fLantern:
		p.toadstool(21, foot-1, 3.4, 8, rGlow)
		p.toadstool(12.5, foot, 4.6, 12.5, rGlow)
		p.toadstool(18, foot, 2.6, 3.6, rGlow)
		edge = 0.8
	case fFlowerBud, fFlower, vFlower2, vFlower3:
		spots := [][2]float64{{10, 7}, {16, 11}, {22, 8}, {13, 4}, {19, 5}}
		pal := [][]rgba{rWhite, rPink, rGold, rBerry, rPink}
		if f == vFlower2 {
			spots = [][2]float64{{9, 9}, {14, 6}, {18, 12}, {23, 6}, {17, 3}}
			pal = [][]rgba{rBerry, rMoon, rBerry, rWhite, rMoon}
		} else if f == vFlower3 {
			spots = [][2]float64{{11, 10}, {21, 11}, {16, 6}, {8, 4}, {24, 4}}
			pal = [][]rgba{rRed, rGold, rRed, rGold, rOrange}
		}
		p.blades(rGrassS, foot, blade{9, 5, -3}, blade{23, 5, 3}, blade{13, 6, -1}, blade{19, 6, 2})
		for i, s := range spots {
			p.limb(16+(s[0]-16)*0.6, foot-1, 0.6, s[0]+0.5, foot-s[1], 0.6, rLeaf[1:4])
			x, y := int(s[0]), thingFoot-int(s[1])-2
			if f == fFlowerBud {
				p.bar(x, y, 1, 2, rPink[2])
				continue
			}
			h := rGold[2]
			if &pal[i][0] == &rGold[0] {
				h = rOrange[1]
			}
			p.bloom(x, y, pal[i], h)
		}
		edge = 0.8
	case fOakSeed, fOakSprout, fFirSeed, fFirSprout, fOakYoung, fFirYoung, fTree, fFir:
		h := map[int]float64{fOakSeed: 4, fFirSeed: 5, fOakSprout: 9, fFirSprout: 12, fOakYoung: 13, fTree: 13, fFirYoung: 16, fFir: 16}[f]
		if f == fFirSeed || f == fFirSprout || f == fFirYoung || f == fFir {
			p.limb(cx, foot-1, 1, cx, foot-4, 0.8, rWood)
			for i := 3; i >= 0; i-- {
				t := float64(i) / 4
				y := foot - 2 - h + h*t
				p.poly(rampFir, 0.62-0.08*t, [2]float64{cx, y - h*0.22}, [2]float64{cx + 1.5 + h*0.38*(t+0.3), y + h*0.24}, [2]float64{cx - 1.5 - h*0.38*(t+0.3), y + h*0.24})
			}
			p.shift(func(x, y int) float64 { return -0.05 * (float64(x) - cx) })
			break
		}
		p.limb(cx, foot-1, 1.1, cx, foot-h, 0.7, rWood)
		if f == fOakSeed {
			p.leaf(cx, foot-4, -4.5, -3, 1.7, rLeaf)
			p.leaf(cx, foot-4, 4.5, -4, 1.7, rLeaf)
			break
		}
		r := h * 0.42
		p.ellipse(cx-r*0.7, foot-h+1, r, r*0.9, rLeaf)
		p.ellipse(cx+r*0.7, foot-h+0.6, r, r*0.9, rLeaf)
		p.ellipse(cx, foot-h-r*0.6, r, r, rLeaf)
		p.foliage(f, 3, 0.25)
	case fStele:
		p.shape(rStone, func(x, y float64) (float64, bool) {
			nx := (x - cx) / (6.4 - 0.6*(foot-y)/24)
			top := foot - 24 + 3*nx*nx + 1.5*nx
			v := 0.66 - 0.3*nx - 0.3*(y-foot+24)/24*0.6 + 0.16*(vnoise(x/2, y/3, 91, 0)-0.5)
			return v, math.Abs(nx) <= 1 && y > top && y < foot-0.5
		})
		p.box(cx+3.6, foot-22, 2.6, 21, 0.3, 0.05, rStone)
		for _, d := range []struct{ x, y int }{{14, 17}, {15, 16}, {16, 16}, {17, 17}, {17, 18}, {16, 19}, {15, 19}, {15, 18}, {13, 18}, {13, 19}, {14, 21}, {15, 22}, {14, 24}, {16, 24}, {14, 26}, {15, 27}, {16, 26}} {
			p.dot(d.x-1, d.y, rGlow[1])
		}
		p.ellipse(cx-5, foot-1.2, 4, 1.8, rLichen)
		p.ellipse(cx+5, foot-1, 3.6, 1.6, rLichen)
		p.moss(12, 9)
	case fBed:
		p.box(cx-7.5, foot-15, 15, 15, 0.6, 0.25, rStraw)
		p.shift(func(x, y int) float64 { return 0.3 * (hashF(x, y, 5) - 0.5) })
		p.ellipse(cx, foot-12.4, 5.6, 2.6, rLichen)
		p.box(cx-6.5, foot-10, 13, 9, 0.7, 0.4, rPlum)
		p.box(cx-6.5, foot-10, 13, 2, 0.9, 0, rCream)
		for i := 0; i < 3; i++ {
			for _, y := range []int{29, 32} {
				p.dot(11+i*5-(y%2), y, rGold[3])
			}
		}
	case fChest:
		p.box(cx-7, foot-7, 14, 7, 0.55, 0.25, rWood)
		p.shape(rWood, func(x, y float64) (float64, bool) {
			t := (foot - 7 - y) / 5
			return 0.95 - 0.4*(1-t), x > cx-7 && x < cx+7 && t >= 0 && t <= 1-0.25*math.Pow(math.Abs(x-cx)/7, 4)
		})
		p.box(cx-7, foot-7, 14, 1, 0.12, 0, rWood)
		for _, x := range []int{10, 21} {
			p.bar(x, thingFoot-12, 1, 12, rIron[3])
		}
		p.bar(15, thingFoot-8, 2, 3, rGold[2])
		p.dot(15, thingFoot-8, rGold[4])
	case fPot:
		for _, x := range []float64{-6, 6, 0} {
			p.ellipse(cx+x, foot-1.6, 3, 2, rStone)
		}
		p.limb(cx-3, foot-3, 1.4, cx-2, foot-5, 0.6, rAmber)
		p.limb(cx+2, foot-3, 1.6, cx+3, foot-6, 0.6, rAmber)
		p.ellipse(cx, foot-8.4, 8, 6.6, rIron)
		p.ellipse(cx, foot-13, 7.8, 2.6, rIron)
		p.ellipse(cx, foot-13, 6.2, 1.7, rLichen)
		p.dot(14, thingFoot-14, rOrange[2])
		p.dot(18, thingFoot-13, rRed[2])
		p.dot(16, thingFoot-13, rCream[4])
	case fWell:
		p.shape(rStone, func(x, y float64) (float64, bool) {
			nx := (x - cx) / 8
			v := 0.68 - 0.32*nx
			if int(y)%4 == 0 || (int(x)+int(y)/4*3)%6 == 0 {
				v -= 0.2
			}
			return v, math.Abs(nx) <= 1 && y > foot-8 && y < foot-0.4-1.6*nx*nx+0.6
		})
		p.ellipse(cx, foot-8, 8, 3.6, rStone)
		p.ellipse(cx, foot-8, 5.8, 2.3, rBlue[:3])
		p.dot(14, thingFoot-9, rBlue[4])
		p.bar(9, thingFoot-24, 2, 15, rWood[2])
		p.bar(21, thingFoot-24, 2, 15, rWood[1])
		p.bar(9, thingFoot-19, 14, 1, rWood[3])
		p.bar(15, thingFoot-18, 1, 5, rStraw[2])
		p.box(cx-1.8, foot-14, 4, 3.4, 0.6, 0.2, rWood)
		p.poly(rRoof, 0.7, [2]float64{cx, foot - 31}, [2]float64{cx, foot - 22}, [2]float64{cx - 11, foot - 21}, [2]float64{cx - 9, foot - 24})
		p.poly(rRoof, 0.4, [2]float64{cx, foot - 31}, [2]float64{cx, foot - 22}, [2]float64{cx + 11, foot - 21}, [2]float64{cx + 9, foot - 24})
	case fScarecrow:
		p.limb(cx, foot-1, 1, cx, foot-16, 1, rWood)
		p.limb(cx-9, foot-16, 1, cx+9, foot-17, 1, rWood)
		p.limb(cx-7, foot-15.6, 1.9, cx+7, foot-16.4, 1.9, rBlue)
		p.poly(rBlue, 0.55, [2]float64{cx - 4, foot - 18}, [2]float64{cx + 4, foot - 18}, [2]float64{cx + 5, foot - 6}, [2]float64{cx - 5, foot - 6})
		p.box(cx-1, foot-12, 3, 3, 0.7, 0, rOrange) // a patch
		for _, s := range []int{-1, 1} {
			for k := 0; k < 3; k++ {
				p.dot(16+s*9, thingFoot-18+k, rStraw[3])
				p.dot(16+s*10, thingFoot-19+k*2, rStraw[2])
			}
		}
		for k := 0; k < 5; k++ {
			p.dot(12+k*2, thingFoot-5, rStraw[3])
		}
		p.ellipse(cx, foot-22, 4.4, 4.2, rStraw)
		p.dot(14, thingFoot-22, eyeInk)
		p.dot(18, thingFoot-22, eyeInk)
		p.bar(14, thingFoot-20, 4, 1, rStraw[0])
		p.ellipse(cx, foot-25.4, 7.4, 1.8, rLeathr)
		p.poly(rLeathr, 0.6, [2]float64{cx - 3.6, foot - 26}, [2]float64{cx - 1, foot - 32}, [2]float64{cx + 2, foot - 31}, [2]float64{cx + 3.6, foot - 26})
		p.box(cx-3.4, foot-27, 7, 1, 0.5, 0, rRed)
	case fFence:
		p.box(cx-8, foot-10, 16, 2.4, 0.75, 0.3, rWood)
		p.box(cx-8, foot-5, 16, 2.4, 0.65, 0.3, rWood)
		for _, x := range []float64{-5, 4} {
			p.box(cx+x-1.5, foot-13, 3.4, 13, 0.72, 0.35, rWood)
			p.box(cx+x-1.5, foot-13.4, 3.4, 1.4, 0.98, 0, rWood)
		}
	case fDen:
		p.rock(cx-6, foot, 6, 7, 61, rStone)
		p.rock(cx+7, foot, 5.6, 6.4, 62, rStone)
		p.rock(cx, foot-4, 9, 8.6, 63, rStone)
		p.shape(rIron[:2], func(x, y float64) (float64, bool) {
			nx, ny := (x-cx)/5, (y-foot+0.5)/9
			return 0.7 + ny, nx*nx+ny*ny <= 1 && y < foot-0.5
		})
		p.moss(14, 14)
		p.bar(13, thingFoot-2, 6, 1, rStraw[2])
	case fNestBox:
		p.box(cx-1.4, foot-14, 3, 14, 0.6, 0.3, rWood)
		p.box(cx-5.5, foot-24, 11, 11, 0.66, 0.2, rWood)
		p.ellipse(cx, foot-18, 2.7, 2.7, rIron[:2])
		p.bar(14, thingFoot-14, 4, 1, rWood[4])
		p.poly(rRoof, 0.7, [2]float64{cx, foot - 31}, [2]float64{cx, foot - 25}, [2]float64{cx - 8, foot - 21.5}, [2]float64{cx - 8, foot - 24})
		p.poly(rRoof, 0.4, [2]float64{cx, foot - 31}, [2]float64{cx, foot - 25}, [2]float64{cx + 8, foot - 21.5}, [2]float64{cx + 8, foot - 24})
	case fSoilDry, fSoilWet:
		r := rSoil
		if f == fSoilWet {
			r = rSoilW
		}
		// Ridges and furrows filling the tile, crumbs on the crests.
		p.shape(r, func(x, y float64) (float64, bool) {
			ty := y - (foot - 15)
			v := []float64{0.3, 0.62, 0.8, 0.5}[int(ty)&3] + 0.16*(hashF(int(x), int(y), 6)-0.5)
			in := x > cx-8 && x < cx+8 && ty > 0 && ty < 16
			corner := (x < cx-7 || x > cx+7) && (ty < 1 || ty > 15)
			return v, in && !corner
		})
		if f == fSoilWet {
			for _, d := range [][2]int{{11, 26}, {19, 30}, {14, 34}} {
				p.dot(d[0], d[1], rBlue[3])
			}
		}
		edge = 0
	default:
		edge = drawCrop(p, f, cx, foot-2)
	}
	return p.finish(edge)
}

// toadstool is a stem and a domed cap, spotted when it is big enough.
func (p *paint) toadstool(x, foot, r, h float64, cap []rgba) {
	p.limb(x, foot-1, r*0.34, x, foot-h, r*0.28, rCream)
	p.shape(cap, func(px, py float64) (float64, bool) {
		nx, ny := (px-x)/r, (py-foot+h)/(r*0.95)
		return lit(nx*0.9, ny*0.9), nx*nx+ny*ny <= 1 && ny < 0.25
	})
	if r > 3 {
		p.dot(int(x-r*0.4), int(foot-h-r*0.5), rWhite[4])
		p.dot(int(x+r*0.4), int(foot-h-r*0.3), rWhite[3])
		p.dot(int(x), int(foot-h-r*0.1), rWhite[4])
	}
}

// foliage breaks what is painted into leaves: small clumps, each lit on its
// own, with dark creases between them.
func (p *paint) foliage(seed int, cell, k float64) {
	p.shift(func(x, y int) float64 {
		fx, fy := float64(x)+0.5, float64(y)+0.5
		d1, d2, qx, qy := worley(fx, fy, cell, seed)
		l := (qx-fx)*0.5 + (qy-fy)*0.8
		v := k * max(-1, min(1, l/(cell*0.45)))
		if d2-d1 < 0.7 {
			v -= k * 0.7
		}
		return v
	})
}

// drawThings lays out things.png: a page at rest, a page leaning left, a page
// leaning right.
func drawThings() *image.NRGBA {
	rows := (thingCount + thingCols - 1) / thingCols
	img := image.NewNRGBA(image.Rect(0, 0, thingW*thingCols, thingH*rows*3))
	for f := 0; f < thingCount; f++ {
		one := drawThing(f)
		for page, lean := range []int{0, -1, 1} {
			blit(img, swayed(one, thingFoot, 2*lean), f%thingCols*thingW, (page*rows+f/thingCols)*thingH)
		}
	}
	return img
}
