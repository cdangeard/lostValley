package main

import (
	"image"
	"math"
)

// trees.png: the big trees, 64 × 80 frames, trunk foot at (32, 75). One row
// per season (spring, summer, autumn, winter) and, for each, three wind
// phases side by side; in a phase, the columns are oaks (5 grown, 1 young)
// then firs (3 grown, 1 young).
const (
	treeKinds  = 10
	treePhases = 3
)

const (
	spring = iota
	summer
	autumn
	winter
	seasonCount
)

var (
	rampBark  = hexes("#2c1a26", "#46292c", "#643e33", "#85583c", "#a77a4a", "#c79e62")
	rampGiant = hexes("#143a3c", "#1c4f42", "#2a6844", "#3f8446", "#5f9f48", "#8bbb50", "#bcd866")
	rampFir   = hexes("#10303c", "#184644", "#245e4a", "#377850", "#569458", "#86b468")
	rampSnow  = hexes("#7f8fc0", "#a9b9dc", "#d2dff0", "#eef5fb", "#ffffff")

	// Crowns, by season: three moods of green so a wood is never one colour.
	rampOaks = [seasonCount][3][]rgba{
		{hexes("#1e5648", "#2f7848", "#4c9a48", "#78ba4e", "#a9d65e", "#d8ee8a"),
			hexes("#2a5c44", "#458042", "#6ba244", "#98c250", "#c4dc68", "#eaf09a"),
			hexes("#7c4a7c", "#ac6a96", "#d890b0", "#f0b4c6", "#fcd6da", "#fff2ee")},
		{hexes("#163f42", "#1f5a46", "#317846", "#4f9646", "#7fb44c", "#b4d460"),
			hexes("#1c4a3e", "#2c683e", "#47853e", "#6ca244", "#9cbe50", "#cbda6c"),
			hexes("#153a4a", "#1d5450", "#2c6e50", "#468a50", "#70a856", "#a4c868")},
		{hexes("#5a2436", "#8c3a34", "#bf5a30", "#e2842e", "#f4b044", "#fcdc7c"),
			hexes("#4e1c3c", "#7a2a3c", "#aa3e36", "#d25c36", "#ee8a48", "#fabc74"),
			hexes("#5c4430", "#866230", "#b38a32", "#d8b03e", "#f0d15a", "#fcee9a")},
		{}, // bare
	}
)

type blob struct{ x, y, r float64 }

// bole draws a trunk from (cx, top) down to the foot, flaring into roots.
func (p *paint) bole(cx, top, foot, w, flare float64, seed int) {
	p.shape(rampBark, func(x, y float64) (float64, bool) {
		t := (y - top) / (foot - top)
		if t < 0 || t > 1 {
			return 0, false
		}
		ang := (x - cx) * 0.9
		half := w/2 + flare*math.Pow(t, 5)*(0.75+0.35*math.Sin(ang+float64(seed)))
		u := (x - cx) / half
		v := 0.66 - 0.36*u - 0.16*u*u
		if g := vnoise(x/1.6, y/7, seed, 0); g < 0.34 { // grooves in the bark
			v -= 0.18
		} else if g > 0.72 {
			v += 0.1
		}
		if y-top < 5 {
			v -= 0.24 // in the crown's shade
		}
		return v, math.Abs(u) <= 1
	})
}

// crown piles clumps of leaves, back ones first, then breaks them up into
// bunches that each catch the light.
func (p *paint) crown(blobs []blob, ramp []rgba, seed int, cell float64) {
	var lo, hi = 1e9, -1e9
	for _, b := range blobs {
		lo, hi = min(lo, b.y-b.r), max(hi, b.y+b.r)
	}
	for i, b := range blobs {
		p.shape(ramp, func(x, y float64) (float64, bool) {
			dx, dy := x-b.x, (y-b.y)*1.08
			a := math.Atan2(dy, dx)
			// A scalloped edge: bunches of leaves sticking out.
			n := math.Round(b.r * 0.95)
			r := b.r * (0.93 + 0.09*math.Abs(math.Sin(a*n/2+float64(i*3+seed))))
			d := math.Hypot(dx, dy)
			if d > r {
				return 0, false
			}
			v := lit(dx/r*0.92, dy/r*0.92)
			v = 0.72*v + 0.2 - 0.26*(y-lo)/(hi-lo)
			// Bunches.
			d1, d2, qx, qy := worley(x, y, cell, seed)
			v += 0.17 * max(-1, min(1, ((qx-x)*0.5+(qy-y)*0.85)/(cell*0.42)))
			if d2-d1 < 0.75 {
				v -= 0.1
			}
			return v, true
		})
		// The clump sinks what lies just under it into shade.
		p.shift(func(x, y int) float64 {
			dx, dy := float64(x)+0.5-b.x, float64(y)+0.5-b.y
			d := math.Hypot(dx, dy)
			if dy > 0 && d > b.r && d < b.r+3 {
				return -0.1
			}
			return 0
		})
	}
}

// boughs draws a fir: skirts of needles, the lowest first.
func (p *paint) boughs(cx, top, foot, half float64, tiers, seed int, ramp []rgba) {
	span := foot - top
	p.limb(cx, top+7, 2.6, cx, top-1, 0.5, ramp)
	for t := tiers - 1; t >= 0; t-- {
		k := float64(t+1) / float64(tiers)
		y0 := top + span*(float64(t)-0.55)/float64(tiers)
		y1 := top + span*k
		w := half * math.Pow(k, 0.85)
		p.shape(ramp, func(x, y float64) (float64, bool) {
			u := (x - cx) / w
			if y < y0 || math.Abs(u) > 1 || y < top {
				return 0, false
			}
			reach := (y - y0) / (y1 - y0)
			// Drooping tips: teeth along the hem.
			tooth := 2.4 * math.Abs(math.Sin(x*0.95+float64(t+seed)))
			hem := y1 + 1.6 - 3*u*u*0.4 - tooth
			if y > hem || math.Abs(u) > 0.1+reach*0.95 {
				return 0, false
			}
			v := 0.6 - 0.3*u + 0.26*(reach-0.5)
			if vnoise(x/1.3, y/2.6, seed+t, 0) < 0.36 {
				v -= 0.15
			}
			if hem-y < 1.4 && u < 0.35 {
				v += 0.2
			}
			return v, true
		})
		p.shift(func(x, y int) float64 {
			fy := float64(y) + 0.5
			if math.Abs(float64(x)+0.5-cx) < w*0.95 && fy > y1-0.5 && fy < y1+3 {
				return -0.1
			}
			return 0
		})
	}
}

// snow lays white on every ledge open to the sky.
func (p *paint) snow(depth int, minX, maxX, below int) {
	orig := append([]bool(nil), p.set...)
	for x := minX; x <= maxX; x++ {
		for y := 1; y < below; y++ {
			if orig[y*p.w+x] && !orig[(y-1)*p.w+x] {
				d := depth - int(hashU(x/2, y/4, 9)%2)
				for k := 0; k < d; k++ {
					if y+k < p.h && orig[(y+k)*p.w+x] {
						p.ramp[(y+k)*p.w+x], p.lvl[(y+k)*p.w+x] = rampSnow, 0.95-0.22*float64(k)
						p.fixed[(y+k)*p.w+x] = false
					}
				}
			}
		}
	}
}

// branches draws a bare winter crown.
func (p *paint) branches(x, y, ang, length, r float64, depth, seed int) {
	x1, y1 := x+math.Cos(ang)*length, y+math.Sin(ang)*length
	p.limb(x, y, r, x1, y1, r*0.7, rampBark)
	if depth == 0 {
		return
	}
	n := 2 + int(hashU(seed, depth, 5)%2)
	for i := 0; i < n; i++ {
		a := ang + (float64(i)-float64(n-1)/2)*0.75 + 0.3*(hashF(seed, i, depth)-0.5)
		p.branches(x1, y1, a, length*(0.66+0.16*hashF(i, seed, 7)), max(0.6, r*0.62), depth-1, seed*7+i+1)
	}
}

// clump scatters the clumps of a crown inside an ellipse, back to front.
func clump(cx, cy, rx, ry, r float64, seed int) []blob {
	var out []blob
	for ring, n := range []int{7, 5, 1} {
		k := []float64{0.74, 0.42, 0}[ring]
		for i := 0; i < n; i++ {
			a := (float64(i)+0.5*float64(ring)+0.4*hashF(i, ring, seed))/float64(n)*2*math.Pi - math.Pi/2
			out = append(out, blob{cx + math.Cos(a)*rx*k, cy + math.Sin(a)*ry*k - float64(ring)*1.5,
				r * (0.86 + 0.3*hashF(i, ring, seed+1))})
		}
	}
	return out
}

func drawTree(kind, season int) *image.NRGBA {
	p := newPaint(treeW, treeH)
	const cx, foot = float64(treeFootX), float64(treeFootY)
	if kind < 6 {
		young := kind == 5
		ramp := rampOaks[season][[]int{0, 1, 2, 0, 1, 0}[kind]]
		if season == spring && kind == 2 {
			ramp = rampOaks[spring][2] // one tree in five blossoms
		} else if season == spring && kind != 2 {
			ramp = rampOaks[spring][kind%2]
		}
		if season == winter {
			w, l := 6.4, 15.0
			if young {
				w, l = 3.4, 9
			}
			p.bole(cx, foot-l*1.7, foot, w, w*0.6, 30+kind)
			for i, a := range []float64{-2.35, -1.57, -0.85} {
				p.branches(cx, foot-l*1.6, a, l*0.8, w*0.3, 3, kind*5+i)
			}
			p.snow(2, 0, treeW-1, treeFootY-8)
			return p.finish(0.85)
		}
		if young {
			p.bole(cx, foot-22, foot, 4, 2.4, 33)
			p.crown(clump(cx, foot-28, 11, 11, 6.6, 6), ramp, 43, 4.4)
			return p.finish(0.8)
		}
		shape := [][5]float64{ // crown: height, rx, ry, clump radius, trunk
			{39, 21, 19, 10.5, 7}, {42, 18, 22, 10, 6.4}, {37, 21, 17, 9.6, 6}, {41, 22, 20, 11, 8}, {38, 17, 18, 9.4, 5.6},
		}[kind]
		p.bole(cx, foot-30, foot, shape[4], 4, 30+kind)
		p.crown(clump(cx+float64(kind%3-1), foot-shape[0], shape[1], shape[2], shape[3], 10+kind*3), ramp, 40+kind, 5)
		return p.finish(0.8)
	}
	young := kind == 9
	ramp := rampFir
	if kind == 7 {
		ramp = hexes("#143a3a", "#1f543f", "#326e43", "#4e8a48", "#7ba652", "#b0c668")
	}
	if young {
		p.bole(cx, foot-8, foot, 3, 1.6, 52)
		p.boughs(cx, foot-38, foot-5, 11, 4, 62, ramp)
	} else {
		k := kind - 6
		p.bole(cx, foot-14, foot, 5.4, 3, 50+k)
		p.boughs(cx, foot-[]float64{71, 64, 68}[k], foot-7, []float64{18, 17, 15}[k], []int{6, 5, 6}[k], 60+k*3, ramp)
	}
	if season == winter {
		p.snow(3, 0, treeW-1, treeFootY-8)
		for t := 0; t < 260; t++ { // snow caught on the boughs
			x, y := int(hashU(t, 1, kind)%treeW), int(hashU(t, 2, kind)%uint32(treeFootY-10))
			if i := y*p.w + x; p.set[i] && p.lvl[i] > 0.62 {
				p.ramp[i], p.lvl[i] = rampSnow, 0.8
				if x+1 < p.w && p.set[i+1] {
					p.ramp[i+1], p.lvl[i+1] = rampSnow, 0.6
				}
			}
		}
	}
	return p.finish(0.8)
}

func drawTrees() image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, treeW*treeKinds*treePhases, treeH*seasonCount))
	for season := 0; season < seasonCount; season++ {
		for k := 0; k < treeKinds; k++ {
			tree := drawTree(k, season)
			for ph, lean := range []int{0, -1, 1} {
				blit(img, swayed(tree, treeFootY, lean), (ph*treeKinds+k)*treeW, season*treeH)
			}
		}
	}
	return img
}

// drawGiantTree draws the giant tree of the first camp: a vast crown over a
// hollow trunk with buttress roots.
func drawGiantTree() image.Image {
	p := newPaint(giantImgW, giantImgH)
	cx, foot := float64(giantFootX), float64(giantFootY)
	for _, r := range [][4]float64{{-12, -62, 7, 9}, {12, 64, 8, 9}, {-9, -36, 11, 8}, {10, 40, 11, 8}, {-3, -13, 12, 7}, {4, 18, 12, 7}} {
		px, py := cx+r[0], foot-22.0
		for k := 1; k <= 8; k++ {
			t := float64(k) / 8
			x := cx + r[0] + (r[1]-r[0])*t
			y := foot - 22 + (12+r[2])*math.Sqrt(t) + 1.6*math.Sin(t*7+r[0])
			p.limb(px, py, r[3]*(1-0.78*(t-0.125)), x, y, r[3]*(1-0.78*t), rampBark)
			px, py = x, y
		}
	}
	p.bole(cx, 74, foot-6, 38, 13, 72)
	p.shift(func(x, y int) float64 { // long folds in the trunk
		if y < 74 {
			return 0
		}
		g := vnoise(float64(x)/4.2, float64(y)/34, 78, 0)
		return 0.34 * (g - 0.5)
	})
	// The hollow: a rounded doorway, planed wood around it, a warm light in.
	hollow := func(grow float64, ramp []rgba, light func(d float64) float64) {
		p.shape(ramp, func(x, y float64) (float64, bool) {
			nx, ny := (x-cx)/(11+grow), (y-(foot-22))/(17+grow)
			d := math.Hypot(nx, ny)
			return light(math.Hypot((x-cx+1)/11, (y-foot+14)/15)), (d <= 1 || y > foot-22 && math.Abs(nx) <= 1) && y < foot-6
		})
	}
	hollow(2.6, rWood, func(d float64) float64 { return 0.7 })
	hollow(0, append(hexes("#1c1020", "#331a24"), rAmber[:4]...), func(d float64) float64 { return 0.86 - 0.8*d })
	p.limb(cx-1, foot-38, 0.5, cx-1, foot-27, 0.5, rIron)
	p.ellipse(cx-1, foot-24, 3, 3.6, rAmber[2:])
	p.dot(giantFootX-2, giantFootY-25, rAmber[4])
	// Moss on whatever faces the sky, ivy up the left of the trunk.
	for x := 0; x < p.w; x++ {
		for y := giantFootY - 60; y < p.h; y++ {
			i := y*p.w + x
			if p.set[i] && !p.set[i-p.w] && hashF(x/2, 0, 73) < 0.75 && math.Abs(float64(x)-cx) > 14 {
				for k := 0; k <= int(hashU(x, 1, 73)%3); k++ {
					p.dot(x, y+k, rLichen[max(1, 3-k)])
				}
				break
			}
		}
	}
	for i := 0; i < 46; i++ {
		t := float64(i) / 46
		x := cx - 17 + 5*math.Sin(t*9) + 2*hashF(i, 1, 5)
		p.ellipse(x, foot-24-t*80, 2.2, 1.7, rLeaf[:4])
	}
	var bl []blob
	for _, b := range [][3]float64{
		{32, 92, 21}, {176, 92, 21}, {60, 104, 20}, {148, 104, 20}, {104, 106, 24},
		{44, 62, 26}, {164, 62, 26}, {78, 86, 26}, {130, 86, 26},
		{70, 36, 25}, {138, 36, 25}, {104, 26, 24}, {104, 66, 32}, {72, 60, 22}, {136, 58, 22}, {104, 44, 22},
	} {
		bl = append(bl, blob{b[0], b[1], b[2]})
	}
	p.crown(bl, rampGiant, 75, 7)
	for i := 0; i < 40; i++ { // pale blossoms in the leaves
		x, y := 12+int(hashU(i, 0, 76)%184), 8+int(hashU(i, 1, 76)%108)
		if p.set[y*p.w+x] {
			p.dot(x, y, rCream[4])
			p.dot(x+1, y, rCream[3])
			p.dot(x, y+1, rPink[3])
		}
	}
	return p.finish(0.8)
}
