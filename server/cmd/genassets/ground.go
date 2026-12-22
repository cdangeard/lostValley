package main

import (
	"image"
	"image/color"
	"math"
)

// The painted ground. Every kind of ground is a few flat bands of colour,
// wide and calm so that what stands on it reads at a glance; the detail comes
// from drawn marks (tufts, flowers, pebbles, dead leaves), not from noise.
// It is painted once per look of the year: green, autumn and winter.

// Looks of the ground (spring and summer share the green one).
const (
	lookGreen = iota
	lookAutumn
	lookWinter
	lookCount
)

type palette struct {
	grass, forest, deep, mist, moss, marsh, hill []rgba
	flowers                                      [2][][]rgba // meadow, blue meadow
	leaves                                       []rgba      // dead leaves on the forest floor
}

var (
	rampPath = hexes("#8a5f48", "#a07452", "#b5895c", "#c69c69", "#d7b27c", "#e6c892")
	rampSand = hexes("#b7946a", "#cbab78", "#dcc08a", "#e9d29e", "#f3e3b8", "#fbf2d4")
	rampRock = hexes("#33324a", "#48475e", "#605f70", "#7b7a82", "#989690", "#b7b3a2", "#d5cfb6")
	rampSlab = hexes("#54536a", "#6e6c7a", "#8a8786", "#a4a092", "#bbb6a0", "#d2ccb2", "#e6e0c6")

	looks3 = [lookCount]palette{
		{
			grass:   hexes("#2f6f4c", "#438748", "#58994a", "#64a54c", "#74b250", "#98c95a", "#c4e07a"),
			forest:  hexes("#1d4140", "#255045", "#2f5f47", "#3b6e48", "#4c7f4b", "#649350"),
			deep:    hexes("#15303a", "#1b3d40", "#234a43", "#2d5844", "#3b6847", "#4e7b4c"),
			mist:    hexes("#22363f", "#2a4247", "#344f4e", "#405d55", "#50705f", "#688870"),
			moss:    hexes("#2e6a42", "#407f42", "#579544", "#71aa49", "#92bf54", "#bcd66c"),
			marsh:   hexes("#2c4a44", "#385b46", "#486d48", "#5c804b", "#769454", "#97aa64"),
			hill:    hexes("#6a5c50", "#80705a", "#968566", "#aa9a74", "#bfb086", "#d5c89e"),
			flowers: [2][][]rgba{{rWhite, rPink, rGold, rWhite}, {rMoon, rBerry, rWhite, rMoon}},
			leaves:  hexes("#7a4a36", "#a06a3e", "#5c4034", "#c08a48"),
		},
		{
			grass:   hexes("#5c5a34", "#767038", "#8f863c", "#a59a42", "#bcae4b", "#d1c25a", "#e6d878"),
			forest:  hexes("#3a2f34", "#4c3c36", "#604a38", "#765a3a", "#8d6d3e", "#a88548"),
			deep:    hexes("#2b2834", "#3a3236", "#4b3e38", "#5e4c3a", "#735c3e", "#8c7046"),
			mist:    hexes("#2c363e", "#384244", "#48504a", "#5a5f50", "#707458", "#8c8c68"),
			moss:    hexes("#4e6238", "#66763a", "#80893c", "#9a9c42", "#b4b04e", "#d0c868"),
			marsh:   hexes("#3c443e", "#4e543e", "#646640", "#7a7844", "#92894e", "#aca062"),
			hill:    hexes("#6e5648", "#866c52", "#9c825e", "#b1976c", "#c6ae80", "#dcc79a"),
			flowers: [2][][]rgba{{rOrange, rGold, rRed, rOrange}, {rBerry, rPlum, rOrange, rGold}},
			leaves:  hexes("#c0562e", "#e08a34", "#8c3a30", "#ecb648"),
		},
		{
			grass:   hexes("#8a9cc4", "#a8b9d8", "#c2d0e6", "#d6e1f0", "#e6eef7", "#f3f8fc", "#ffffff"),
			forest:  hexes("#5e6e92", "#7686a8", "#909fbe", "#a9b7d0", "#c1cde0", "#d9e2ee"),
			deep:    hexes("#4a5a7c", "#5f7092", "#7888a8", "#929fbc", "#adb9d0", "#c8d2e2"),
			mist:    hexes("#54647c", "#687990", "#7f90a4", "#97a7b8", "#b0becb", "#cad5de"),
			moss:    hexes("#8a9cc0", "#a6b6d2", "#bfcce0", "#d3deec", "#e4ecf5", "#f4f8fc"),
			marsh:   hexes("#5c6c84", "#728298", "#8a9aac", "#a2b0c0", "#bac6d2", "#d2dbe4"),
			hill:    hexes("#7c84a0", "#959db6", "#aeb6ca", "#c5ccdb", "#d9dfe9", "#ecf0f5"),
			flowers: [2][][]rgba{{}, {}},
			leaves:  hexes("#8a6a5c", "#a4846c", "#6e5656", "#b89a7c"),
		},
	}
)

func grassy(t int) bool {
	return t == tGrass || t == tGrassFlowers || t == tGrassBlue || t == tRoots
}

func woody(t int) bool { return t == tForestFloor || t == tDeepForest || t == tMistForest }

// rigid ground keeps its square edges: built or worked by hand.
func rigid(t int) bool {
	switch t {
	case tBridge, tTilled, tFloor, tWall, tRuinFloor, tRuinWall:
		return true
	}
	return false
}

// A groundMap knows the kind of ground of every pixel of the valley.
type groundMap struct {
	w, h int
	ter  []int8
}

func (g *groundMap) at(x, y int) int {
	x, y = max(0, min(g.w-1, x)), max(0, min(g.h-1, y))
	return int(g.ter[y*g.w+x])
}

// run counts the pixels of the same ground from (x, y) along (dx, dy), up to n.
func (g *groundMap) run(x, y, dx, dy, n int) int {
	t := g.at(x, y)
	for k := 1; k <= n; k++ {
		if g.at(x+dx*k, y+dy*k) != t {
			return k - 1
		}
	}
	return n
}

// readGround decides each pixel's kind of ground: the kinds of the nearby
// tiles vote, each weighed by its distance (a Gaussian half a tile wide),
// from a point nudged by noise. Stair steps round off into curves, and
// meadows, woods and banks meet along soft, wandering lines. Built ground
// keeps its square edges.
func readGround(m tiledMap) *groundMap {
	w, h := m.Width, m.Height
	data := m.Layers[0].Data
	tileAt := func(x, y int) int {
		x, y = max(0, min(w-1, x)), max(0, min(h-1, y))
		return data[y*w+x] - 1
	}
	g := &groundMap{w: w * tile, h: h * tile, ter: make([]int8, w*tile*h*tile)}
	var score [terrainCount]float64
	for py := 0; py < g.h; py++ {
		for px := 0; px < g.w; px++ {
			own := tileAt(px/tile, py/tile)
			if t, ok := stumpEdge(tileAt, own, px, py); ok {
				g.ter[py*g.w+px] = int8(t)
				continue
			}
			if rigid(own) {
				g.ter[py*g.w+px] = int8(own)
				continue
			}
			fx, fy := float64(px)+0.5, float64(py)+0.5
			fx += (fbm(fx, fy, 20, 1, 3) - 0.5) * 9
			fy += (fbm(fx, fy, 20, 2, 3) - 0.5) * 9
			gx, gy := fx/tile-0.5, fy/tile-0.5 // in tile-centre units
			clear(score[:])
			for j := int(math.Floor(gy)) - 1; j <= int(math.Floor(gy))+2; j++ {
				for i := int(math.Floor(gx)) - 1; i <= int(math.Floor(gx))+2; i++ {
					t := tileAt(i, j)
					if rigid(t) {
						continue
					}
					dx, dy := gx-float64(i), gy-float64(j)
					score[t] += math.Exp(-(dx*dx + dy*dy) / (2 * 0.45 * 0.45))
				}
			}
			best := own
			for t := range score {
				if score[t] > score[best] {
					best = t
				}
			}
			g.ter[py*g.w+px] = int8(best)
		}
	}
	return g
}

// band picks a flat colour of the ramp for v in [0, 1].
func band(ramp []rgba, v float64) rgba {
	return ramp[max(0, min(len(ramp)-1, int(math.Floor(v*float64(len(ramp))))))]
}

// drawGround paints the valley in one of its looks.
func drawGround(g *groundMap, terrain image.Image, look int) *image.NRGBA {
	pal := &looks3[look]
	img := image.NewNRGBA(image.Rect(0, 0, g.w, g.h))
	set := func(x, y int, c rgba, a uint8) {
		if x >= 0 && y >= 0 && x < g.w && y < g.h {
			img.SetNRGBA(x, y, color.NRGBA{c.R, c.G, c.B, a})
		}
	}
	for py := 0; py < g.h; py++ {
		for px := 0; px < g.w; px++ {
			c, a := groundPixel(g, pal, terrain, look, px, py)
			set(px, py, c, a)
		}
	}
	drawMarks(g, pal, look, func(x, y int, c rgba) { set(x, y, c, 255) })
	return img
}

// groundPixel is the bare ground at a pixel, before the marks.
func groundPixel(g *groundMap, pal *palette, terrain image.Image, look, px, py int) (rgba, uint8) {
	t := g.at(px, py)
	fx, fy := float64(px), float64(py)
	// Light falls in broad pools; a finer noise frays the bands' edges.
	broad := fbm(fx, fy, 46, 3, 3)
	fray := vnoise(fx/2.4, fy/2.4, 5, 0) - 0.5
	v := 0.48 + 0.52*(broad-0.5) + 0.07*fray

	// Shade cast by what stands north of this pixel.
	shade := 0.0
	if t != tCliff && t != tRuinWall && t != tBark && t != tWater {
		for k := 1; k <= 7; k++ {
			if u := g.at(px, py-k); u == tCliff || u == tRuinWall || u == tBark {
				shade = 0.34 - 0.02*float64(k)
				break
			}
		}
	}
	north := g.at(px, py-1)
	soft := func(ramp []rgba) (rgba, uint8) {
		// Grass and undergrowth overhang what lies south of them.
		if !grassy(t) && (grassy(north) || grassy(g.at(px, py-2))) && t != tMoss {
			shade += 0.17
		}
		return band(ramp, v-shade), 255
	}

	switch t {
	case tWater:
		return waterPixel(g, look, px, py)
	case tGrass, tGrassFlowers, tGrassBlue, tRoots:
		south := g.at(px, py+1)
		if !grassy(south) && south != tMoss && south != tMarsh {
			if south == tWater || south == tSand || south == tPath || south == tHill {
				return pal.grass[1], 255 // the turf's edge, seen from the front
			}
		}
		if s2 := g.at(px, py+2); s2 == tPath || s2 == tSand || s2 == tWater {
			return pal.grass[5], 255 // its lit lip
		}
		return soft(pal.grass)
	case tForestFloor:
		return soft(pal.forest)
	case tDeepForest:
		return soft(pal.deep)
	case tMistForest:
		return soft(pal.mist)
	case tMoss:
		return soft(pal.moss)
	case tHill:
		return soft(pal.hill)
	case tPath:
		// Worn paler along the middle.
		edge := min(g.run(px, py, 0, -1, 7), g.run(px, py, 0, 1, 7), g.run(px, py, -1, 0, 7), g.run(px, py, 1, 0, 7))
		v += 0.03*float64(edge) - 0.08
		return soft(rampPath)
	case tSand:
		if w := g.run(px, py, 1, 0, 3); w < 3 && g.at(px+w+1, py) == tWater {
			shade += 0.2 // wet
		} else if w := g.run(px, py, -1, 0, 3); w < 3 && g.at(px-w-1, py) == tWater {
			shade += 0.2
		}
		return soft(rampSand)
	case tMarsh:
		if p := fbm(fx, fy, 22, 12, 2); p > 0.6 {
			switch {
			case p > 0.63 && fbm(fx, fy-1, 22, 12, 2) <= 0.64:
				return hex("#9cc6c4"), 255 // the sky at a puddle's rim
			case p > 0.68:
				return hex("#3c6c78"), 255
			case p > 0.62:
				return hex("#4c8088"), 255
			}
			return pal.marsh[0], 255
		}
		return soft(pal.marsh)
	case tBark:
		return barkPixel(g, look, px, py), 255
	case tHollow:
		return hollowPixel(px, py, shade), 255
	case tCliff:
		return cliffPixel(g, pal, px, py), 255
	case tRuinWall:
		return ruinWallPixel(g, px, py), 255
	case tRuinFloor:
		return slabPixel(pal, px, py, v-shade), 255
	case tBridge:
		return bridgePixel(g, px, py), 255
	}
	r8, g8, b8, _ := terrain.At(t*tile+px%tile, py%tile).RGBA()
	return color.RGBA{uint8(r8 >> 8), uint8(g8 >> 8), uint8(b8 >> 8), 255}, 255
}

// waterPixel tints the animated water that shows underneath: foam on the
// shore, the sandy bottom seen through the shallows, then clear.
func waterPixel(g *groundMap, look, px, py int) (rgba, uint8) {
	for k := 1; k <= 7; k++ { // the shade of a bridge or a cliff
		if u := g.at(px, py-k); u == tBridge || u == tCliff || u == tRuinWall || u == tBark {
			return hex("#142a4c"), []uint8{150, 140, 120, 100, 80, 56, 32}[k-1]
		}
	}
	d := min(g.run(px, py, 0, -1, 9), g.run(px, py, 0, 1, 9), g.run(px, py, -1, 0, 9), g.run(px, py, 1, 0, 9))
	wave := vnoise(float64(px)/5, float64(py)/5, 7, 0)
	d2 := float64(d) + 2.4*(wave-0.5)
	if g.at(px, py-1) != tWater || g.at(px, py-2) != tWater {
		return hex("#3f5a5c"), 190 // the bank drops into the water
	}
	switch {
	case d2 < 1.2:
		return hex("#eefaf2"), 210
	case d2 < 2.4:
		return hex("#a4dccc"), 130
	case d2 < 4.4:
		return hex("#6fc4b4"), 96
	case d2 < 6.6:
		return hex("#58acac"), 56
	}
	return rgba{}, 0
}

// cliffPixel draws a rock mass seen from the south: a trodden top, a lit
// rim, then a face of tall broken columns.
func cliffPixel(g *groundMap, pal *palette, px, py int) rgba {
	const face = 15
	fx, fy := float64(px), float64(py)
	foot := g.run(px, py, 0, 1, face+2)
	top := g.run(px, py, 0, -1, 3)
	if foot > face {
		if top < 2 {
			return rampRock[1]
		}
		d1, d2, qx, qy := worley(fx, fy, 9, 15)
		v := 0.72 + 0.12*((qx-fx)*0.5+(qy-fy)*0.8)/5
		if d2-d1 < 0.9 {
			v -= 0.16
		}
		if fbm(fx, fy, 14, 16, 2) > 0.6 {
			return band(pal.hill, 0.5+0.3*(d1/9))
		}
		return band(rampRock, v)
	}
	if foot >= face-1 {
		return rampRock[6]
	}
	// Columns of uneven width, each lit from the left, cut by ledges.
	jag := fx + 2.5*(vnoise(fy/4, 3, 18, 0)-0.5)
	col := math.Floor(jag / 6)
	in := jag/6 - col
	h := hashF(int(col), px/96, 19)
	v := 0.74 - 0.34*in + 0.2*(h-0.5) - 0.02*float64(face-foot)
	if ledge := (float64(foot) + 7*h); int(ledge)%6 == 0 && h > 0.3 {
		v += 0.16
	}
	if in > 0.86 {
		v -= 0.16
	}
	if foot < 2 {
		v = 0.1
	}
	return band(rampRock, v)
}

// ruinWallPixel draws a worn wall: its broad top, then its front of blocks.
func ruinWallPixel(g *groundMap, px, py int) rgba {
	foot := g.run(px, py, 0, 1, 12)
	fx, fy := float64(px), float64(py)
	if foot >= 10 { // the top
		l, r := g.run(px, py, -1, 0, 2), g.run(px, py, 1, 0, 2)
		n := g.run(px, py, 0, -1, 2)
		v := 0.8 + 0.2*(vnoise(fx/4, fy/4, 22, 0)-0.5)
		if fbm(fx, fy, 11, 23, 2) > 0.58 {
			return band(rLichen, 0.35+0.5*vnoise(fx/2, fy/2, 24, 0))
		}
		if n == 0 || l == 0 {
			v = 0.95
		} else if r == 0 || foot == 10 {
			v = 0.62
		}
		return band(rampSlab, v)
	}
	row := (9 - foot) / 5
	bx := (px + row*5) % 10
	v := 0.5 + 0.18*(hashF((px+row*5)/10, py/tile*2+row, 25)-0.5) - 0.02*float64(9-foot)
	switch {
	case (9-foot)%5 == 0:
		v += 0.12
	case (9-foot)%5 == 4 || bx == 9:
		v -= 0.26
	}
	if foot < 2 && hashF(px/2, py/tile, 26) < 0.5 {
		return rLichen[1+foot]
	}
	return band(rampSlab, v)
}

// slabPixel draws old paving: uneven slabs, bevelled, grass in the joints.
func slabPixel(pal *palette, px, py int, v float64) rgba {
	const s = 12
	row := py / s
	off := (row * 7) % s
	col := (px + off) / s
	ix, iy := (px+off)%s, py%s
	// Some slabs are split in two.
	if h := hashF(col, row, 28); h < 0.12 && ix > 5 {
		ix -= 6
	} else if h > 0.9 && iy > 5 {
		iy -= 6
	}
	if fbm(float64(px), float64(py), 26, 17, 3) > 0.6+0.12*hashF(col, row, 31) {
		return band(pal.grass, 0.32+0.4*vnoise(float64(px)/3, float64(py)/3, 32, 0))
	}
	switch {
	case ix == 0 || iy == 0:
		if hashF(px/3, py/3, 29) < 0.3 {
			return pal.grass[1]
		}
		return rampSlab[1]
	case ix == 1 || iy == 1:
		return band(rampSlab, v+0.12)
	}
	return band(rampSlab, v-0.04+0.2*(hashF(col, row, 30)-0.5))
}

// bridgePixel draws planks laid across the way, held by two long beams.
func bridgePixel(g *groundMap, px, py int) rgba {
	up, down := g.run(px, py, 0, -1, 4), g.run(px, py, 0, 1, 4)
	if g.at(px, py-5) != tBridge && up < 4 {
		return []rgba{rWood[0], rWood[4], rWood[3], rWood[0]}[up]
	}
	if g.at(px, py+5) != tBridge && down < 4 {
		return []rgba{rWood[0], rWood[2], rWood[4], rWood[0]}[down]
	}
	plank := px / 5
	in := px % 5
	v := 0.62 + 0.2*(hashF(plank, py/96, 33)-0.5)
	if vnoise(float64(px), float64(py)/6, 34, 0) < 0.3 {
		v -= 0.12
	}
	switch in {
	case 0:
		return rWood[0]
	case 1:
		v += 0.14
	}
	if (up == 5 || down == 5) && in == 3 {
		return rIron[3]
	}
	return band(rWood, v)
}

// ---------- marks ----------

// mark is a tiny drawing: a row of characters per line, each a palette slot.
type mark []string

var (
	tufts = []mark{
		{"a   a ", " a a b", " ab b ", "  bbc "},
		{" a    ", " a  a ", "b ab b", " cbbc "},
		{"   a  ", "a  b a", " b b b", "  cbc "},
		{"  a  ", "a b a", " bcb "},
		{"a a", "bcb"},
		{"a", "b"},
	}
	ferns = []mark{
		{"a   a", " a a ", "  b  ", " c c "},
		{" a a ", "a b a", " aba ", "  c  "},
		{"a  ", " ab", "b c"},
	}
	stones = []mark{
		{" aa ", "abbc", " cc "},
		{"ab", "cc"},
		{" ab", "abc", "ccd"},
		{"a", "c"},
	}
	fallen = []mark{{"ab"}, {"a", "b"}, {"a ", "ba"}, {"ab", " a"}, {"a"}}
	twigs  = []mark{{"a   ", " ab ", "  bb"}, {"  aa", "ab  "}, {"b a", " a "}}
	rings  = []mark{{" aaa  ", "    aa"}, {"aaa ", "   a"}, {" aa "}}
)

// drawMarks scatters the drawn details over the ground.
func drawMarks(g *groundMap, pal *palette, look int, set func(x, y int, c rgba)) {
	put := func(m mark, x, y int, cols []rgba, ok func(t int) bool) {
		for _, d := range [][2]int{{0, 0}, {len(m[0]) - 1, 0}, {0, len(m) - 1}, {len(m[0]) - 1, len(m) - 1}} {
			if !ok(g.at(x+d[0], y+d[1])) {
				return
			}
		}
		for j, row := range m {
			for i, ch := range row {
				if ch != ' ' && int(ch-'a') < len(cols) {
					set(x+i, y+j, cols[ch-'a'])
				}
			}
		}
	}
	scatter := func(cell, seed int, f func(x, y int, r uint32, h float64)) {
		for j := 0; j*cell < g.h; j++ {
			for i := 0; i*cell < g.w; i++ {
				x := i*cell + int(hashU(i, j, seed)%uint32(cell))
				y := j*cell + int(hashU(i, j, seed+1)%uint32(cell))
				f(x, y, hashU(i, j, seed+2), hashF(i, j, seed+3))
			}
		}
	}
	pick := func(ms []mark, r uint32) mark { return ms[r%uint32(len(ms))] }

	// Tufts, thicker in some places than others.
	scatter(8, 200, func(x, y int, r uint32, h float64) {
		t := g.at(x, y)
		dense := fbm(float64(x), float64(y), 48, 210, 2)
		switch {
		case grassy(t) && h < 0.08+0.7*max(0, dense-0.42)*2:
			ramp := pal.grass
			if r%3 == 0 {
				put(pick(tufts, r>>4), x, y, []rgba{ramp[2], ramp[1], ramp[1]}, grassy)
			} else {
				put(pick(tufts, r>>4), x, y, []rgba{ramp[6], ramp[4], ramp[1]}, grassy)
			}
		case t == tMoss && h < 0.3:
			put(pick(tufts, r), x, y, []rgba{pal.moss[5], pal.moss[4], pal.moss[1]}, func(t int) bool { return t == tMoss })
		case t == tMarsh && h < 0.34:
			put(pick(tufts, r), x, y, []rgba{pal.marsh[5], pal.marsh[4], pal.marsh[0]}, func(t int) bool { return t == tMarsh })
		case t == tHill && h < 0.16:
			put(pick(tufts, r), x, y, []rgba{rLeafY[3], rLeafY[2], pal.hill[0]}, func(t int) bool { return t == tHill })
		case woody(t):
			ramp := pal.forest
			if t == tDeepForest {
				ramp = pal.deep
			} else if t == tMistForest {
				ramp = pal.mist
			}
			same := func(u int) bool { return u == t }
			switch {
			case h < 0.14:
				put(pick(ferns, r), x, y, []rgba{ramp[5], ramp[4], ramp[0]}, same)
			case h < 0.36:
				l := pal.leaves
				put(pick(fallen, r), x, y, []rgba{l[r>>8%4], l[(r>>8+1)%4]}, same)
			case h < 0.4:
				put(pick(twigs, r), x, y, []rgba{rBarkM(3), rBarkM(1)}, same)
			case h < 0.44:
				put(pick(stones, r), x, y, []rgba{rampRock[4], rampRock[3], rampRock[1], ramp[0]}, same)
			}
		}
	})
	// Flowers grow in drifts of one or two colours.
	scatter(6, 220, func(x, y int, r uint32, h float64) {
		t := g.at(x, y)
		if !grassy(t) && t != tMoss {
			return
		}
		set2, density := 0, 0.004
		drift := fbm(float64(x), float64(y), 34, 230, 2)
		switch t {
		case tGrassFlowers:
			density = 0.3
		case tGrassBlue:
			set2, density = 1, 0.3
		case tMoss:
			density = 0.05
		}
		density += 1.6 * max(0, drift-0.62)
		fl := pal.flowers[set2]
		if len(fl) == 0 || h > density {
			return
		}
		kind := int(vnoise(float64(x)/40, float64(y)/40, 240, 0)*6+float64(r%2)) % len(fl)
		p := fl[kind]
		heart := rGold[2]
		if kind == 2 && set2 == 0 {
			heart = rOrange[1]
		}
		ok := func(u int) bool { return grassy(u) || u == tMoss }
		if r>>3%3 == 0 {
			put(mark{"a", "b"}, x, y, []rgba{p[4], pal.grass[1]}, ok)
			return
		}
		put(mark{" a ", "aba", " c "}, x, y, []rgba{p[4], heart, p[2]}, ok)
		put(mark{"d"}, x+1, y+3, []rgba{{}, {}, {}, pal.grass[1]}, ok)
	})
	// Dead leaves lie on the meadow in autumn.
	if look == lookAutumn {
		scatter(8, 250, func(x, y int, r uint32, h float64) {
			if t := g.at(x, y); (grassy(t) || t == tPath || t == tMoss) && h < 0.3 {
				put(pick(fallen, r), x, y, []rgba{pal.leaves[r>>8%4], pal.leaves[(r>>8+1)%4]}, func(u int) bool { return u != tWater })
			}
		})
	}
	// Pebbles on the paths, shells and ripples on the sand, stones on the hills.
	scatter(9, 260, func(x, y int, r uint32, h float64) {
		t := g.at(x, y)
		same := func(u int) bool { return u == t }
		stone := []rgba{rampRock[6], rampRock[5], rampRock[2], rampRock[1]}
		switch t {
		case tPath:
			if h < 0.17 {
				put(pick(stones, r), x, y, []rgba{rampPath[5], rampSlab[4], rampPath[0], rampPath[1]}, same)
			} else if h < 0.3 {
				put(mark{"aa "}, x, y, []rgba{rampPath[1]}, same)
			}
		case tSand:
			if h < 0.3 {
				put(pick(rings, r), x, y, []rgba{rampSand[1]}, same)
			} else if h < 0.34 {
				put(mark{"ab", " c"}, x, y, []rgba{rWhite[4], rPink[3], rampSand[0]}, same)
			}
		case tHill:
			if h < 0.34 {
				put(pick(stones, r), x, y, stone, same)
			}
		case tGrass, tGrassFlowers, tGrassBlue:
			if h < 0.025 {
				put(pick(stones, r), x, y, stone, grassy)
			}
		}
	})
}

func rBarkM(i int) rgba { return rampBark[i] }

// drawCurrent is the mask of flowing water: full on the river, fading into
// the pond around its mouths.
func drawCurrent(g *groundMap) *image.NRGBA {
	W, H := g.w, g.h
	isWater := func(x, y int) bool { return g.at(x, y) == tWater }
	mask := image.NewNRGBA(image.Rect(0, 0, W, H))
	for py := 0; py < H; py++ {
		for px := 0; px < W; px++ {
			if !isWater(px, py) {
				continue
			}
			tx, ty := px/tile, py/tile
			best := 99.0
			for dy := -4; dy <= 4; dy++ {
				for dx := -4; dx <= 4; dx++ {
					if riverTiles[[2]int{tx + dx, ty + dy}] {
						cx, cy := float64((tx+dx)*tile+8), float64((ty+dy)*tile+8)
						best = min(best, math.Hypot(cx-float64(px), cy-float64(py))/tile)
					}
				}
			}
			a := max(0, min(1, 1-(best-0.6)/3.2))
			if a > 0 {
				mask.SetNRGBA(px, py, color.NRGBA{255, 255, 255, uint8(a * 255)})
			}
		}
	}
	return mask
}
