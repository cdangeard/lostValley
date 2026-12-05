package main

import (
	"image/color"
	"math"
	"math/rand"
)

// The wider valley, 96 × 64. The first valley keeps its corner; around it:
//   - north-east, the deep wood of the Sylve d'Orme-Creux (firs), with a
//     mossy fairy ring where mushrooms grow;
//   - east, past the river, rocky hills with cliffs, rocks and firs;
//   - south, the river widens into the Étang des Saules, ringed with marsh
//     and reeds;
//   - south-west, flowering meadows, oak groves and berry bushes;
//   - south-east, the ruins of old Orme-Creux in a forest clearing.
//
// Old standing stones (steles) tell a little of the valley's past.
const (
	worldW = 96
	worldH = 64
)

// ---------- art ----------

func drawWildTerrain(c canvas) {
	r := rand.New(rand.NewSource(303))

	c.fill(tDeepForest, hex("#2c4d27"))
	c.speckle(tDeepForest, r, 46, hex("#243f20"), hex("#375f30"), hex("#5a4a30"), hex("#4a3d27"))

	c.fill(tHill, hex("#9c916f"))
	c.speckle(tHill, r, 34, hex("#887e5e"), hex("#b0a684"), hex("#7f8287"))
	c.px(tHill, 4, 5, hex("#6f7176"))
	c.px(tHill, 11, 11, hex("#6f7176"))

	c.fill(tCliff, hex("#6f6a62"))
	for y := 3; y < tile; y += 4 {
		c.rect(tCliff, 0, y, tile, 1, hex("#56524b"))
	}
	c.rect(tCliff, 0, 0, tile, 2, hex("#9a9384"))
	c.speckle(tCliff, r, 10, hex("#7f796f"), hex("#4b4842"))

	c.fill(tMarsh, hex("#55703f"))
	c.speckle(tMarsh, r, 30, hex("#45602f"), hex("#67844a"), hex("#6e6440"))
	c.rect(tMarsh, 2, 4, 4, 2, hex("#4c7480"))
	c.rect(tMarsh, 9, 11, 5, 2, hex("#4c7480"))
	c.px(tMarsh, 3, 4, hex("#7fa8b4"))
	c.px(tMarsh, 10, 11, hex("#7fa8b4"))

	c.fill(tMoss, hex("#5f8e3b"))
	c.speckle(tMoss, r, 36, hex("#6fa045"), hex("#4f7a30"), hex("#86b25a"))
	for _, p := range [][2]int{{3, 3}, {12, 6}, {6, 12}} {
		c.px(tMoss, p[0], p[1], hex("#e8f2c8"))
	}

	c.fill(tRuinFloor, hex("#a59e8c"))
	for y := 0; y < tile; y += 8 {
		c.rect(tRuinFloor, 0, y, tile, 1, hex("#8a8474"))
	}
	c.rect(tRuinFloor, 7, 0, 1, 8, hex("#8a8474"))
	c.rect(tRuinFloor, 3, 8, 1, 8, hex("#8a8474"))
	c.rect(tRuinFloor, 12, 8, 1, 8, hex("#8a8474"))
	c.speckle(tRuinFloor, r, 14, hex("#6f8a4a"), hex("#b6af9c"))

	c.fill(tRuinWall, hex("#878171"))
	for y := 0; y < tile; y += 5 {
		c.rect(tRuinWall, 0, y, tile, 1, hex("#666052"))
		off := (y / 5 % 2) * 4
		for x := off; x < tile; x += 8 {
			c.rect(tRuinWall, x, y, 1, 5, hex("#666052"))
		}
	}
	c.rect(tRuinWall, 0, 0, tile, 2, hex("#b3ac98"))
	c.speckle(tRuinWall, r, 8, hex("#5f7d3f"))

	grass, grassD, grassL := hex("#5f9e4a"), hex("#4f8a3e"), hex("#78b55a")
	c.fill(tGrassBlue, grass)
	c.speckle(tGrassBlue, r, 20, grassD, grassL)
	for _, p := range [][2]int{{2, 9}, {9, 2}, {12, 12}, {6, 5}} {
		c.px(tGrassBlue, p[0], p[1], hex("#8fb8f0"))
		c.px(tGrassBlue, p[0]+1, p[1], hex("#b49ae6"))
	}
}

func drawNature(c canvas) {
	r := rand.New(rand.NewSource(404))
	trunk, trunkD := hex("#6e4a2b"), hex("#553820")
	leaf, leafD, leafL := hex("#3d8a46"), hex("#2f6e3a"), hex("#58a85c")

	// Oak: a seedling, a sapling, a young tree; then the grown tree.
	c.rect(fOakSeed, 8, 9, 1, 6, leafD)
	c.disc(fOakSeed, 6, 9, 2, leaf)
	c.disc(fOakSeed, 10.5, 8, 2, leafL)
	c.px(fOakSeed, 10, 8, leaf)
	c.rect(fOakSprout, 8, 8, 1, 6, trunk)
	c.disc(fOakSprout, 8.5, 7, 2.8, leaf)
	c.disc(fOakSprout, 7.5, 6.5, 1.3, leafL)
	c.rect(fOakYoung, 7, 9, 2, 6, trunk)
	c.rect(fOakYoung, 7, 9, 1, 6, trunkD)
	c.disc(fOakYoung, 8, 6.5, 4.5, leafD)
	c.disc(fOakYoung, 7.5, 5.5, 3, leaf)
	c.disc(fOakYoung, 6.5, 4.5, 1.3, leafL)

	// Fir: a dark cone in tiers.
	fir := func(f int, top, base, half int) {
		for y := top; y < base; y++ {
			w := 1 + (y-top)*half/(base-top)
			c.rect(f, 8-w, y, 2*w, 1, hex("#1f5a3a"))
			if (y-top)%3 == 2 {
				c.rect(f, 8-w, y, 2*w, 1, hex("#174a2f"))
			}
			c.px(f, 8-w, y, hex("#2f7a4e"))
		}
	}
	c.rect(fFir, 7, 12, 2, 4, trunkD)
	fir(fFir, 1, 13, 6)
	c.rect(fFirStump, 5, 10, 6, 4, trunkD)
	c.rect(fFirStump, 5, 10, 6, 2, hex("#b98d58"))
	c.px(fFirStump, 7, 11, hex("#8a6239"))
	c.rect(fFirSeed, 7, 13, 2, 2, trunkD)
	fir(fFirSeed, 8, 14, 2)
	c.rect(fFirSprout, 8, 12, 1, 3, trunkD)
	fir(fFirSprout, 6, 13, 3)
	c.rect(fFirYoung, 7, 13, 2, 3, trunkD)
	fir(fFirYoung, 3, 14, 5)

	// Rock coming up: pebbles, then a small stone.
	grey, greyL, greyD := hex("#979aa1"), hex("#b8bbc1"), hex("#7d8087")
	c.disc(fRockPebbles, 6, 12, 1.5, greyD)
	c.disc(fRockPebbles, 10, 13, 1.2, grey)
	c.px(fRockPebbles, 8, 11, greyL)
	c.disc(fRockSmall, 8, 11, 4, greyD)
	c.disc(fRockSmall, 7.5, 10.5, 3, grey)
	c.px(fRockSmall, 6, 9, greyL)

	// A low tuft of grass coming back.
	for i := 0; i < 6; i++ {
		x := 4 + i*2
		h := 2 + r.Intn(3)
		c.rect(fGrassTuft, x, tile-h, 1, h, []color.RGBA{hex("#8cc063"), hex("#6fa64b")}[i%2])
	}

	// Reeds: tall stems with brown cattails.
	reed := func(f, n, tallMin, tallMax int, heads bool) {
		for i := 0; i < n; i++ {
			x := 2 + i*12/n + r.Intn(2)
			h := tallMin + r.Intn(tallMax-tallMin+1)
			c.rect(f, x, tile-h, 1, h, []color.RGBA{hex("#7d9a48"), hex("#93ad55"), hex("#68843c")}[i%3])
			if heads && i%2 == 0 {
				c.rect(f, x, tile-h, 1, 3, hex("#6b4426"))
			}
		}
	}
	reed(fReed, 8, 9, 14, true)
	reed(fReedYoung, 6, 5, 9, false)
	reed(fReedSeed, 3, 2, 4, false)
	for i := 0; i < 7; i++ {
		c.rect(fReedCut, 2+i*2, 13, 1, 3, hex("#93ad55"))
	}

	// Berry bush: a seedling, a bare bush, a bush heavy with berries.
	c.rect(fBushSeed, 6, 12, 1, 3, trunk)
	c.rect(fBushSeed, 9, 11, 1, 4, trunk)
	c.disc(fBushSeed, 6, 11, 2.2, hex("#6a9a3a"))
	c.disc(fBushSeed, 9.5, 10, 2.4, hex("#7fb048"))
	// A low, wide mound of small leaves on woody stems: not a tree.
	bush := func(f int) {
		for x := 3; x <= 12; x += 3 {
			c.rect(f, x, 12, 1, 4, trunk)
		}
		for y := 6; y < 14; y++ {
			for x := 0; x < tile; x++ {
				dx, dy := (float64(x)+0.5-8)/7.5, (float64(y)+0.5-10.5)/4.5
				if dx*dx+dy*dy <= 1 {
					c.px(f, x, y, hex("#557f2c"))
				}
			}
		}
		c.disc(f, 5, 8.5, 2.6, hex("#6a9a3a"))
		c.disc(f, 10.5, 8, 2.8, hex("#6a9a3a"))
		c.disc(f, 4.5, 7.5, 1, hex("#8fbf5a"))
		c.disc(f, 10, 7, 1, hex("#8fbf5a"))
	}
	bush(fBushBare)
	bush(fBushBerries)
	for _, p := range [][2]int{{3, 10}, {6, 7}, {11, 7}, {8, 11}, {12, 11}, {9, 8}} {
		c.rect(fBushBerries, p[0], p[1], 2, 2, hex("#5a3fa8"))
		c.px(fBushBerries, p[0], p[1], hex("#9a84e0"))
	}

	// Mushrooms: buttons, then a cluster of red caps.
	cream := hex("#efe2c0")
	c.rect(fMushSmall, 6, 12, 1, 2, cream)
	c.rect(fMushSmall, 5, 11, 3, 1, hex("#c0473a"))
	c.rect(fMushSmall, 10, 13, 1, 1, cream)
	c.rect(fMushSmall, 9, 12, 3, 1, hex("#c0473a"))
	for _, m := range [][3]int{{5, 9, 3}, {11, 11, 2}, {8, 13, 2}} {
		x, y, w := m[0], m[1], m[2]
		c.rect(fMush, x, y, 2, 4, cream)
		c.rect(fMush, x-w+1, y-2, 2*w, 2, hex("#c0473a"))
		c.rect(fMush, x-w+2, y-3, 2*w-2, 1, hex("#c0473a"))
		c.px(fMush, x-1, y-2, cream)
		c.px(fMush, x+1, y-3, cream)
	}

	// Meadow flowers: buds, then open blooms.
	stem := hex("#4f9a35")
	for _, p := range [][2]int{{4, 9}, {8, 7}, {12, 10}} {
		c.rect(fFlowerBud, p[0], p[1]+1, 1, 15-p[1]-1, stem)
		c.px(fFlowerBud, p[0], p[1], hex("#e9b8cf"))
		c.rect(fFlower, p[0], p[1]+1, 1, 15-p[1]-1, stem)
	}
	for i, p := range [][2]int{{4, 7}, {8, 5}, {12, 8}} {
		col := []color.RGBA{hex("#f3e7a1"), hex("#e9a3c9"), hex("#b49ae6")}[i]
		c.rect(fFlower, p[0]-1, p[1], 3, 3, col)
		c.px(fFlower, p[0], p[1]+1, hex("#d9a93a"))
	}

	// Stele: an old standing stone carved with spirals, moss at its foot.
	c.rect(fStele, 4, 2, 8, 13, hex("#8d8a80"))
	c.rect(fStele, 5, 1, 6, 1, hex("#8d8a80"))
	c.rect(fStele, 4, 2, 1, 13, hex("#aaa69a"))
	c.rect(fStele, 11, 2, 1, 13, hex("#6f6c64"))
	for _, p := range [][2]int{{7, 4}, {8, 4}, {6, 5}, {9, 5}, {6, 6}, {8, 6}, {7, 7}, {7, 9}, {8, 10}, {7, 11}} {
		c.px(fStele, p[0], p[1], hex("#5c6a8a"))
	}
	c.rect(fStele, 3, 14, 10, 2, hex("#5f8e3b"))
	c.px(fStele, 5, 13, hex("#6fa045"))
}

// ---------- map ----------

// noise is smooth value noise in [0, 1), cells wide.
type noise struct {
	cells  float64
	gw, gh int
	values []float64
}

func newNoise(r *rand.Rand, cells float64) *noise {
	n := &noise{cells: cells, gw: int(worldW/cells) + 2, gh: int(worldH/cells) + 2}
	n.values = make([]float64, n.gw*n.gh)
	for i := range n.values {
		n.values[i] = r.Float64()
	}
	return n
}

func (n *noise) at(x, y int) float64 {
	fx, fy := float64(x)/n.cells, float64(y)/n.cells
	x0, y0 := int(fx), int(fy)
	tx, ty := smooth(fx-float64(x0)), smooth(fy-float64(y0))
	v := func(i, j int) float64 { return n.values[j*n.gw+i] }
	a := v(x0, y0)*(1-tx) + v(x0+1, y0)*tx
	b := v(x0, y0+1)*(1-tx) + v(x0+1, y0+1)*tx
	return a*(1-ty) + b*ty
}

func smooth(t float64) float64 { return t * t * (3 - 2*t) }

type stele struct {
	x, y int
	text string
}

var steles = []stele{
	{72, 53, "Ici se dressait Orme-Creux, la cité des elfes. Les racines ont tout repris, et elles reprendront encore."},
	{80, 11, "Cercle des fées. Ne cueille pas tout : ce que tu laisses revient, et se répand."},
	{20, 41, "Étang des Saules. Les roseaux gardent les berges ; coupe-les, ils repoussent à la saison suivante."},
	{86, 28, "Au-delà des collines, la route de Valcendre. On dit qu'un dragon dort sous ces pierres."},
}

// widen grows the first valley to 96 × 64 around its corner.
func widen(first tiledMap) tiledMap {
	r := rand.New(rand.NewSource(505))
	nBase, nDetail, nCliff := newNoise(r, 9), newNoise(r, 4), newNoise(r, 5)

	ground := make([]int, worldW*worldH)
	legacy := func(x, y int) bool { return x < mapW && y < mapH }
	set := func(x, y, t int) {
		if x >= 0 && y >= 0 && x < worldW && y < worldH && !legacy(x, y) {
			ground[y*worldW+x] = t + 1
		}
	}
	get := func(x, y int) int { return ground[y*worldW+x] - 1 }
	old := first.Layers[0].Data
	for y := 0; y < mapH; y++ {
		for x := 0; x < mapW; x++ {
			ground[y*worldW+x] = old[y*mapW+x]
		}
	}

	ell := func(x, y int, cx, cy, rx, ry float64) float64 {
		dx, dy := (float64(x)-cx)/rx, (float64(y)-cy)/ry
		return math.Sqrt(dx*dx + dy*dy)
	}

	// Ground, tile by tile.
	for y := 0; y < worldH; y++ {
		for x := 0; x < worldW; x++ {
			if legacy(x, y) {
				continue
			}
			nb, nd := nBase.at(x, y), nDetail.at(x, y)
			t := tGrass
			switch f := r.Float64(); {
			case f < 0.07:
				t = tGrassFlowers
			case f < 0.11 && y > 30:
				t = tGrassBlue
			}
			// The northern wood runs along the top; it deepens to the east.
			deep := float64(x-54)/34 + float64(24-y)/20 + (nb-0.5)*0.5
			if y < 6+int(nd*3) {
				t = tForestFloor
			}
			if deep > 0.8 {
				t = tForestFloor
			}
			if deep > 1.05 {
				t = tDeepForest
			}
			// The hills east of the river.
			if e := ell(x, y, 78, 33, 19, 9) + (nb-0.5)*0.45; e < 1 {
				t = tHill
				if nCliff.at(x, y) > 0.76 && nDetail.at(x, y) > 0.45 && e < 0.85 {
					t = tCliff
				}
			}
			// The south-east wood around the ruins.
			if e := ell(x, y, 74, 55, 22, 11) + (nb-0.5)*0.4; e < 1 && t != tHill && t != tCliff {
				t = tForestFloor
				if e < 0.5 {
					t = tGrass
				}
			}
			// The western and southern edges are wooded.
			if x < 3+int(nd*3) || y > worldH-4-int(nd*3) || x > worldW-4-int(nd*2) {
				if t == tGrass || t == tGrassFlowers || t == tGrassBlue {
					t = tForestFloor
				}
			}
			// The marsh, then the pond.
			if e := ell(x, y, 31, 48, 10, 7) + (nb-0.5)*0.35; e < 1.75 {
				t = tMarsh
				if e < 1.15 {
					t = tSand
				}
				if e < 1 {
					t = tWater
				}
				if e >= 1.15 && nd > 0.74 {
					t = tWater // pools in the marsh
				}
			}
			// The fairy ring, a mossy clearing in the deep wood.
			if e := ell(x, y, 80, 9, 5, 4) + (nd-0.5)*0.3; e < 1 {
				t = tMoss
			}
			set(x, y, t)
		}
	}

	// The river carries on south from the first valley into the pond, then
	// out of it to the southern edge.
	riverX := 31
	for x := 0; x < mapW; x++ {
		if get(x, mapH-1) == tWater {
			riverX = x // the westmost water tile of the last row
			break
		}
	}
	riverX++ // the river is 4 wide: its second tile
	for y := mapH; y < worldH; y++ {
		if y%5 == 0 {
			riverX += r.Intn(3) - 1
		}
		if y > 41 && y < 54 {
			continue // the pond
		}
		for dx := -1; dx <= 2; dx++ {
			set(riverX+dx, y, tWater)
			riverTiles[[2]int{riverX + dx, y}] = true
		}
		for _, sx := range []int{riverX - 2, riverX + 3} {
			if get(sx, y) != tWater {
				set(sx, y, tSand)
			}
		}
	}

	// Ruins of Orme-Creux: a paved floor with broken walls.
	rx0, ry0, rw, rh := 66, 49, 13, 9
	for y := ry0; y < ry0+rh; y++ {
		for x := rx0; x < rx0+rw; x++ {
			set(x, y, tRuinFloor)
			edge := x == rx0 || y == ry0 || x == rx0+rw-1 || y == ry0+rh-1
			if edge && r.Float64() < 0.62 {
				set(x, y, tRuinWall)
			}
		}
	}
	for _, p := range [][2]int{{69, 51}, {75, 51}, {69, 55}, {75, 55}} {
		set(p[0], p[1], tRuinWall) // pillars
	}

	// Paths: east from the bridge through the hills, then south to the ruins;
	// and from the first valley's edge down to the pond.
	paths := map[[2]int]bool{}
	path := func(x, y int) {
		if x <= 0 || y <= 0 || x >= worldW-1 || y >= worldH-1 || legacy(x, y) {
			return
		}
		switch get(x, y) {
		case tWater:
			set(x, y, tBridge)
		default:
			set(x, y, tPath)
		}
		paths[[2]int{x, y}] = true
	}
	for x := mapW - 2; x <= 71; x++ {
		// The first valley's road stopped two tiles short of its edge.
		ground[17*worldW+x], ground[18*worldW+x] = tPath+1, tPath+1
		paths[[2]int{x, 17}], paths[[2]int{x, 18}] = true, true
	}
	for y := 17; y <= ry0; y++ {
		path(70, y)
		path(71, y)
	}
	for y := ry0; y < ry0+rh-1; y++ {
		set(70, y, tRuinFloor) // a way in through the north wall
		set(71, y, tRuinFloor)
	}
	for y := mapH; y <= 40; y++ {
		path(20, y)
	}
	for x := 20; x <= 23; x++ {
		path(x, 40)
	}
	// A track along the hills' western foot, down to the pond's east bank.
	for y := 19; y <= 44; y++ {
		path(46, y)
	}
	for x := 39; x <= 46; x++ {
		path(x, 44)
	}
	// Into the deep wood, to the fairy ring; and up to the hills' lookout.
	for x := 72; x <= 80; x++ {
		path(x, 17)
		path(x, 18)
	}
	for y := 13; y <= 16; y++ {
		path(80, y)
	}
	for x := 72; x <= 85; x++ {
		path(x, 29)
	}

	// Objects: the first valley's, minus its old right and bottom border.
	var objects []tiledObject
	occupied := map[[2]int]bool{}
	nextID := 0
	for _, o := range first.Layers[1].Objects {
		x, y := int(o.X)/tile, int(o.Y)/tile
		nextID = max(nextID, o.ID)
		if (x == mapW-1 && y > 0) || (y == mapH-1 && x > 0) {
			continue
		}
		objects = append(objects, o)
		occupied[[2]int{x, y}] = true
	}
	nextID++
	for _, s := range steles {
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				occupied[[2]int{s.x + dx, s.y + dy}] = true
			}
		}
		set(s.x, s.y, tMoss)
	}
	add := func(kind string, x, y int, young bool) {
		if occupied[[2]int{x, y}] || paths[[2]int{x, y}] || legacy(x, y) {
			return
		}
		occupied[[2]int{x, y}] = true
		o := tiledObject{ID: nextID, Type: kind, X: float64(x * tile), Y: float64(y * tile),
			Width: tile, Height: tile, Visible: true}
		if young {
			o.Properties = []tiledProp{{Name: "stade", Type: "int", Value: youngStage[kind](r)}}
		}
		objects = append(objects, o)
		nextID++
	}
	free := func(x, y int) bool {
		if x < 0 || y < 0 || x >= worldW || y >= worldH || legacy(x, y) || occupied[[2]int{x, y}] || paths[[2]int{x, y}] {
			return false
		}
		switch get(x, y) {
		case tWater, tCliff, tRuinWall, tBridge, tPath, tRuinFloor:
			return false
		}
		return true
	}

	// The new edges get a border of trees, firs in the north-east.
	border := func(x, y int) {
		if !free(x, y) {
			return
		}
		if get(x, y) == tDeepForest || get(x, y) == tHill {
			add("sapin", x, y, false)
		} else {
			add("arbre", x, y, false)
		}
	}
	for x := mapW; x < worldW; x++ {
		border(x, 0)
	}
	for x := 0; x < worldW; x++ {
		border(x, worldH-1)
	}
	for y := 1; y < worldH-1; y++ {
		if y >= mapH {
			border(0, y)
		}
		border(worldW-1, y)
	}

	// Then each kind of ground gets what grows there.
	type growth struct {
		kind string
		p    float64
	}
	flora := map[int][]growth{
		tForestFloor:  {{"arbre", 0.32}, {"buisson-baies", 0.02}, {"champignon", 0.012}},
		tDeepForest:   {{"sapin", 0.36}, {"arbre", 0.06}, {"champignon", 0.04}},
		tMoss:         {{"champignon", 0.14}},
		tHill:         {{"rocher", 0.12}, {"sapin", 0.04}},
		tGrass:        {{"arbre", 0.018}, {"fleur-des-pres", 0.02}, {"buisson-baies", 0.01}},
		tGrassFlowers: {{"fleur-des-pres", 0.08}, {"buisson-baies", 0.01}},
		tGrassBlue:    {{"fleur-des-pres", 0.08}, {"arbre", 0.02}},
		tMarsh:        {{"roseau", 0.26}, {"herbes", 0.05}},
	}
	for y := 1; y < worldH-1; y++ {
		for x := 1; x < worldW-1; x++ {
			if !free(x, y) {
				continue
			}
			for _, g := range flora[get(x, y)] {
				if r.Float64() < g.p {
					add(g.kind, x, y, r.Float64() < 0.15)
					break
				}
			}
		}
	}
	// Patches of tall grass in the new meadows, and oak groves to the south-west.
	grassy := func(x, y int) bool {
		t := get(x, y)
		return t == tGrass || t == tGrassFlowers || t == tGrassBlue || t == tMarsh
	}
	for i := 0; i < 40; i++ {
		cx, cy := r.Intn(worldW), r.Intn(worldH)
		if legacy(cx, cy) || !grassy(cx, cy) {
			continue
		}
		for j := 0; j < 5; j++ {
			x, y := cx+r.Intn(3)-1, cy+r.Intn(3)-1
			if free(x, y) && grassy(x, y) {
				add("herbes", x, y, false)
			}
		}
	}
	// Flowers come in drifts, and groves with berry bushes dot the meadows.
	for i := 0; i < 26; i++ {
		cx, cy := r.Intn(worldW), r.Intn(worldH)
		if legacy(cx, cy) || !grassy(cx, cy) || get(cx, cy) == tMarsh {
			continue
		}
		for j := 0; j < 6; j++ {
			x, y := cx+r.Intn(5)-2, cy+r.Intn(5)-2
			if free(x, y) && grassy(x, y) && get(x, y) != tMarsh {
				add("fleur-des-pres", x, y, r.Float64() < 0.3)
			}
		}
	}
	for i := 0; i < 9; i++ {
		cx, cy := 50+r.Intn(16), 22+r.Intn(24)
		if !grassy(cx, cy) {
			continue
		}
		for j := 0; j < 8; j++ {
			x, y := cx+r.Intn(5)-2, cy+r.Intn(5)-2
			if free(x, y) && grassy(x, y) {
				kind := "arbre"
				if j%3 == 2 {
					kind = "buisson-baies"
				}
				add(kind, x, y, r.Float64() < 0.3)
			}
		}
	}
	for i := 0; i < 6; i++ {
		cx, cy := 5+r.Intn(16), 36+r.Intn(22)
		for j := 0; j < 7; j++ {
			x, y := cx+r.Intn(5)-2, cy+r.Intn(5)-2
			if free(x, y) && grassy(x, y) {
				add("arbre", x, y, r.Float64() < 0.3)
			}
		}
	}

	markers := append(first.Layers[2].Objects, riverLine(nextID))
	nextID++
	for _, s := range steles {
		markers = append(markers, tiledObject{ID: nextID, Name: "stele", Type: "stele",
			X: float64(s.x * tile), Y: float64(s.y * tile), Width: tile, Height: tile, Visible: true,
			Properties: []tiledProp{{Name: "texte", Type: "string", Value: s.text}}})
		nextID++
	}

	m := first
	m.Width, m.Height = worldW, worldH
	m.NextObjectID = nextID
	m.Layers = []tiledLayer{
		{ID: 1, Name: "sol", Type: "tilelayer", Width: worldW, Height: worldH, Data: ground, Opacity: 1, Visible: true},
		{ID: 2, Name: "ressources", Type: "objectgroup", DrawOrder: "topdown", Objects: objects, Opacity: 1, Visible: true},
		{ID: 3, Name: "reperes", Type: "objectgroup", DrawOrder: "topdown", Objects: markers, Opacity: 1, Visible: true},
	}
	m.Tilesets = []tiledTileset{terrainTileset()}
	return m
}

// youngStage draws a young stage for each species planted young on the map.
var youngStage = map[string]func(*rand.Rand) int{
	"arbre":               func(r *rand.Rand) int { return r.Intn(3) },
	"sapin":               func(r *rand.Rand) int { return r.Intn(3) },
	"rocher":              func(r *rand.Rand) int { return r.Intn(2) },
	"roseau":              func(r *rand.Rand) int { return r.Intn(2) },
	"buisson-baies":       func(r *rand.Rand) int { return r.Intn(2) },
	"champignon":          func(r *rand.Rand) int { return 0 },
	"fleur-des-pres":      func(r *rand.Rand) int { return 0 },
	"herbes":              func(r *rand.Rand) int { return 0 },
	"lanterne-des-brumes": func(r *rand.Rand) int { return 0 },
}

// terrainTileset describes terrain.png and what each tile means.
func terrainTileset() tiledTileset {
	prop := func(name string, v any) tiledProp {
		typ := "bool"
		if _, ok := v.(string); ok {
			typ = "string"
		}
		return tiledProp{Name: name, Type: typ, Value: v}
	}
	blocking, cultivable, edge := prop("bloquant", true), prop("cultivable", true), prop("lisiere", true)
	biome := func(b string) tiledProp { return prop("biome", b) }
	return tiledTileset{
		FirstGID: 1, Name: "terrain", Image: "../tiles/terrain.png",
		ImageWidth: tile * terrainCount, ImageHeight: tile,
		TileWidth: tile, TileHeight: tile, TileCount: terrainCount, Columns: terrainCount,
		Tiles: []tiledTile{
			{ID: tGrass, Properties: []tiledProp{cultivable, biome("prairie")}},
			{ID: tGrassFlowers, Properties: []tiledProp{cultivable, biome("prairie")}},
			{ID: tForestFloor, Properties: []tiledProp{edge, biome("foret")}},
			{ID: tPath, Properties: []tiledProp{biome("chemin")}},
			{ID: tWater, Properties: []tiledProp{blocking, prop("eau", true), biome("eau")}},
			{ID: tSand, Properties: []tiledProp{biome("sable")}},
			{ID: tTilled, Properties: []tiledProp{cultivable}},
			{ID: tBridge, Properties: []tiledProp{biome("chemin")}},
			{ID: tFloor, Properties: []tiledProp{biome("maison")}},
			{ID: tWall, Properties: []tiledProp{blocking}},
			{ID: tDeepForest, Properties: []tiledProp{edge, biome("sous-bois")}},
			{ID: tHill, Properties: []tiledProp{biome("colline")}},
			{ID: tCliff, Properties: []tiledProp{blocking}},
			{ID: tMarsh, Properties: []tiledProp{biome("marais")}},
			{ID: tMoss, Properties: []tiledProp{biome("mousse")}},
			{ID: tRuinFloor, Properties: []tiledProp{biome("ruines")}},
			{ID: tRuinWall, Properties: []tiledProp{blocking}},
			{ID: tGrassBlue, Properties: []tiledProp{cultivable, biome("prairie")}},
			{ID: tRoots, Properties: []tiledProp{blocking}},
			{ID: tMistForest, Properties: []tiledProp{edge, biome("brume")}},
		},
	}
}

// drawRoots fills the giant tree's trunk tile (the client draws the tree).
func drawRoots(c canvas) {
	c.fill(tRoots, hex("#563622"))
	for y := 2; y < tile; y += 5 {
		c.rect(tRoots, 0, y, tile, 1, hex("#43291a"))
	}
}
