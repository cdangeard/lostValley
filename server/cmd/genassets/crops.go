package main

import "math"

// drawCrop draws what grows in a plot, its foot at y; it returns the
// strength of the outline.
func drawCrop(p *paint, f int, cx, foot float64) float64 {
	fy := int(foot)
	tops := func(ramp []rgba, h float64) { // a root's leaves
		p.leaf(cx-1, foot-5, -5, -h*0.7, 1.7, ramp)
		p.leaf(cx+1, foot-5, 5, -h*0.75, 1.7, ramp)
		p.leaf(cx, foot-5, -1.6, -h, 1.8, ramp)
		p.leaf(cx, foot-5, 2.4, -h*0.9, 1.7, ramp)
	}
	grain := func(stalk, ear []rgba) {
		for i, x := range []float64{-6, 5.6, -3, 2.6, 0} {
			h := 14 + 2.4*hashF(i, f, 3)
			lean := x * 0.22
			p.limb(cx+x*0.8, foot-1, 0.6, cx+x+lean, foot-h, 0.6, stalk)
			for k := 0.0; k < 3; k++ {
				p.ellipse(cx+x+lean*1.1, foot-h-1.6*k, 1.7-0.25*k, 1.4, ear)
			}
		}
		p.leaf(cx-2, foot-4, -5, -4, 1, stalk)
		p.leaf(cx+2, foot-5, 5, -3, 1, stalk)
	}
	pods := func(leaf, pod []rgba) {
		p.limb(cx, foot-1, 0.9, cx, foot-17, 0.7, rWood)
		for i, l := range [][3]float64{{-1, 16, 4}, {1, 15, 4}, {-1, 10, 5}, {1, 8, 5}, {0, 18, 3}} {
			p.ellipse(cx+l[0]*3.6, foot-l[1], l[2]*0.85, l[2]*0.72, leaf)
			_ = i
		}
		p.foliage(f, 3, 0.2)
		for _, d := range [][2]float64{{-4.4, 8.5}, {4.6, 12}, {1, 6}, {-1.5, 14}} {
			p.limb(cx+d[0], foot-d[1], 1.3, cx+d[0]+1, foot-d[1]+4, 1, pod)
		}
	}
	root := func(ramp, leaves []rgba) {
		tops(leaves, 11)
		p.ellipse(cx, foot-3.6, 5.4, 4.4, ramp)
	}

	switch f {
	case fSeed:
		for _, d := range [][2]int{{12, 3}, {16, 5}, {20, 3}, {14, 8}, {18, 9}} {
			p.dot(d[0], fy-d[1], rStraw[3])
			p.dot(d[0], fy-d[1]+1, rSoil[0])
		}
		return 0
	case fSprout:
		for _, x := range []float64{-4.5, 0.5, 5} {
			p.leaf(cx+x, foot-2, -2.4, -3.4, 1.1, rLeaf)
			p.leaf(cx+x, foot-2, 2.4, -4, 1.1, rLeaf)
		}
	case fYoung:
		tops(rLeaf, 9)
		p.leaf(cx, foot-3, -7, -2, 1.5, rLeaf)
		p.leaf(cx, foot-3, 7, -2, 1.5, rLeaf)
	case fRipeNavet:
		root(rWhite, rLeaf)
		p.shift(func(x, y int) float64 { return 0 })
		p.ellipse(cx, foot-6.6, 4, 1.4, rPlum[2:])
	case fRipeNavetLune:
		root(rMoon, rBerry)
		p.dot(14, fy-5, rWhite[4])
		p.dot(18, fy-3, rWhite[4])
	case fRipeBle:
		grain(rStraw, rStraw)
	case fRipeBleAmbre:
		grain(rAmber[:3], rAmber)
	case fRipeFeve:
		pods(rLeaf, rLeafY)
	case fRipeFeveRonce:
		pods(rBrambl, rRed)
	case fRipeCarotte:
		for i := -3.0; i <= 3; i++ {
			p.leaf(cx+i*0.5, foot-5, i*2, -12+math.Abs(i)*1.6, 1, rLeaf)
		}
		p.poly(rOrange, 0.6, [2]float64{cx - 3.6, foot - 6}, [2]float64{cx + 3.6, foot - 6}, [2]float64{cx + 1.6, foot}, [2]float64{cx - 1.6, foot})
		p.ellipse(cx, foot-6, 3.8, 1.8, rOrange)
		p.dot(14, fy-4, rOrange[0])
		p.dot(17, fy-3, rOrange[0])
	case fRipePommeDeTerre:
		for _, l := range [][4]float64{{-5, 8, 4, 3.4}, {5, 8, 4, 3.4}, {0, 11, 5, 4}, {-2.4, 7, 4, 3}, {3, 6.4, 3.6, 3}} {
			p.ellipse(cx+l[0], foot-l[1], l[2], l[3], rLeaf)
		}
		p.foliage(f, 3, 0.25)
		p.bloom(13, fy-13, rWhite, rGold[2])
		p.bloom(19, fy-10, rWhite, rGold[2])
		p.ellipse(cx-4.4, foot-2, 3, 2.2, rSpud)
		p.ellipse(cx+3.6, foot-1.8, 3.2, 2.2, rSpud)
	case fRipeTomate:
		p.limb(cx, foot-1, 0.8, cx, foot-21, 0.8, rWood)
		for _, l := range [][4]float64{{-3.4, 16, 3.6, 3}, {3.6, 14, 3.6, 3}, {-3, 9, 4, 3.2}, {3.4, 7, 4, 3.2}, {0, 19, 3, 2.4}} {
			p.ellipse(cx+l[0], foot-l[1], l[2], l[3], rLeaf)
		}
		p.foliage(f, 3, 0.22)
		for _, d := range [][2]float64{{-4.4, 12}, {4.8, 9.6}, {-1, 5.4}, {1.8, 15}} {
			p.ellipse(cx+d[0], foot-d[1], 2.4, 2.3, rRed)
			p.dot(int(cx+d[0]), int(foot-d[1]-2.2), rLeaf[1])
		}
	case fRipeFraise:
		for _, l := range [][4]float64{{-5.4, 6, 4, 3}, {5.4, 6, 4, 3}, {0, 9, 5, 3.6}, {0, 5, 5, 3}} {
			p.ellipse(cx+l[0], foot-l[1], l[2], l[3], rLeaf)
		}
		p.foliage(f, 3, 0.25)
		for _, d := range [][2]float64{{-6, 2.6}, {0, 2.2}, {6, 2.6}, {-2.6, 8}, {4, 7}} {
			p.limb(cx+d[0], foot-d[1]-0.6, 1.9, cx+d[0], foot-d[1]+1.4, 0.8, rRed)
			p.dot(int(cx+d[0]), int(foot-d[1]-2), rLeaf[3])
			p.dot(int(cx+d[0]), int(foot-d[1]), rGold[3])
		}
		p.bloom(13, fy-11, rWhite, rGold[2])
	case fRipeCitrouille:
		p.leaf(cx-3, foot-8, -5, -4, 3, rLeaf)
		p.leaf(cx+4, foot-8, 5, -3, 2.8, rLeaf)
		p.ellipse(cx-4.4, foot-5, 4, 4.8, rOrange)
		p.ellipse(cx+4.4, foot-5, 4, 4.8, rOrange)
		p.ellipse(cx, foot-5, 4.2, 5.4, rOrange)
		p.limb(cx, foot-10, 1.2, cx+1.6, foot-13, 0.9, rLeaf[:3])
	case fWithered:
		r := rSpud
		p.leaf(cx-2, foot-1, -5, -6, 1.2, r)
		p.leaf(cx+1, foot-1, 5, -7, 1.2, r)
		p.leaf(cx, foot-1, 0, -9, 1.1, r)
		p.leaf(cx+1, foot-8, 4, 3, 1.2, r)
		p.leaf(cx-2, foot-6, -4, 3, 1.1, r)
	case fWeeds:
		p.blades(rLeafY, foot, blade{10, 9, -3}, blade{21, 11, 3}, blade{13, 13, -1}, blade{18, 10, 2}, blade{9, 6, -3}, blade{23, 7, 2})
		p.leaf(cx, foot-1, -7, -4, 1.7, rLeaf)
		p.leaf(cx, foot-1, 7, -5, 1.7, rLeaf)
		p.leaf(cx, foot-1, 2, -9, 1.7, rLeaf)
		p.bloom(12, fy-14, rGold, rOrange[1])
		p.bloom(21, fy-12, rGold, rOrange[1])
	}
	return 0.82
}
