package main

import (
	"image"
	"image/color"
	"math"
	"math/rand"
)

// The Bois des Brumes, 40 rows added south of the wider valley (96 × 64 →
// 96 × 104). The river runs on into it; a trail leaves the ruins of
// Orme-Creux to the south, another the south-western meadows, and both lead
// to the Cœur des Brumes, a clear glade ringed with old standing stones. On
// the way: the Lac Gris, firs and oaks, and the lanternes des brumes, pale
// mushrooms that glow in the fog.
//
// A hidden tile layer "brume" marks where the mist lies. Everything north of
// row 64 is drawn exactly as before, so saved resources keep their IDs; the
// new nodes take IDs after them.
const (
	fullW = worldW
	fullH = 104

	// The Cœur des Brumes.
	gladeX, gladeY, gladeRX, gladeRY = 54, 88, 7.0, 5.0
	// The Lac Gris.
	lakeX, lakeY, lakeRX, lakeRY = 15, 88, 6.0, 4.0
)

var mistSteles = []stele{
	{73, 61, "Bois des Brumes. La brume garde ce qu'elle cache ; ce que tu as vu, tu le gardes."},
	{gladeX, gladeY, "Cœur des Brumes. Les elfes d'Orme-Creux venaient ici écouter la forêt respirer. La brume ne s'y pose jamais."},
	{22, 85, "Lac Gris. Par temps clair, on dit qu'on voit le fond. Personne ne se souvient d'un temps clair."},
}

func newNoiseSized(r *rand.Rand, cells float64, w, h int) *noise {
	n := &noise{cells: cells, gw: int(float64(w)/cells) + 2, gh: int(float64(h)/cells) + 2}
	n.values = make([]float64, n.gw*n.gh)
	for i := range n.values {
		n.values[i] = r.Float64()
	}
	return n
}

// mistWood grows the map south with the misty wood.
func mistWood(m tiledMap) tiledMap {
	r := rand.New(rand.NewSource(606))
	nEdge, nDetail := newNoiseSized(r, 7, fullW, fullH), newNoiseSized(r, 4, fullW, fullH)

	ground := make([]int, fullW*fullH)
	copy(ground, m.Layers[0].Data) // same width: the old rows come first
	set := func(x, y, t int) {
		if x >= 0 && y >= 0 && x < fullW && y < fullH {
			ground[y*fullW+x] = t + 1
		}
	}
	get := func(x, y int) int { return ground[y*fullW+x] - 1 }
	ell := func(x, y int, cx, cy, rx, ry float64) float64 {
		dx, dy := (float64(x)-cx)/rx, (float64(y)-cy)/ry
		return math.Sqrt(dx*dx + dy*dy)
	}
	glade := func(x, y int) float64 {
		return ell(x, y, gladeX, gladeY, gladeRX, gladeRY) + (nDetail.at(x, y)-0.5)*0.3
	}
	mist := make([]bool, fullW*fullH)

	// Ground: an ordinary wood for a few rows, then the mist.
	for y := worldH; y < fullH; y++ {
		for x := 0; x < fullW; x++ {
			t := tForestFloor
			if float64(y) >= 65+5*nEdge.at(x, 3) {
				t = tMistForest
				mist[y*fullW+x] = true
			}
			if g := glade(x, y); g < 1 {
				t = tMoss
				mist[y*fullW+x] = false
			}
			if e := ell(x, y, lakeX, lakeY, lakeRX, lakeRY) + (nEdge.at(x, y)-0.5)*0.4; e < 1.3 {
				t = tSand
				if e < 1 {
					t = tWater
				}
			}
			set(x, y, t)
		}
	}
	// The mist creeps a little over the glade's rim, never into it.
	for y := worldH; y < fullH; y++ {
		for x := 0; x < fullW; x++ {
			if g := glade(x, y); g >= 0.85 && g < 1 && r.Float64() < 0.5 {
				mist[y*fullW+x] = true
			}
		}
	}

	// The river carries on south through the wood.
	riverX := 0
	for x := 0; x < fullW; x++ {
		if get(x, worldH-1) == tWater {
			riverX = x + 1
			break
		}
	}
	for y := worldH; y < fullH; y++ {
		if y%6 == 0 {
			riverX += r.Intn(3) - 1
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

	// Trails. Old tiles they cross lose what stood on them.
	paths := map[[2]int]bool{}
	cleared := map[[2]int]bool{}
	path := func(x, y int) {
		if x <= 0 || y <= 0 || x >= fullW-1 || y >= fullH-1 {
			return
		}
		switch get(x, y) {
		case tWater:
			set(x, y, tBridge)
		case tMoss, tRuinFloor, tBridge:
		default:
			set(x, y, tPath)
		}
		paths[[2]int{x, y}] = true
		cleared[[2]int{x, y}] = true
	}
	trail := func(wide bool, pts ...[2]int) {
		for i := 1; i < len(pts); i++ {
			a, b := pts[i-1], pts[i]
			x, y := a[0], a[1]
			for {
				path(x, y)
				if wide {
					if a[0] == b[0] {
						path(x+1, y)
					} else {
						path(x, y+1)
					}
				}
				if x == b[0] && y == b[1] {
					break
				}
				x += sign(b[0] - x)
				y += sign(b[1] - y)
			}
		}
	}
	// From the ruins: a gap in their south wall, then down into the wood.
	for _, x := range []int{70, 71} {
		set(x, 57, tRuinFloor)
		cleared[[2]int{x, 57}] = true
	}
	trail(true, [2]int{70, 58}, [2]int{70, 74}, [2]int{64, 74}, [2]int{64, 81}, [2]int{58, 81}, [2]int{58, 84})
	// From the south-western meadows, past the lake, over the river.
	trail(false, [2]int{14, 56}, [2]int{14, 66}, [2]int{24, 66}, [2]int{24, 80}, [2]int{46, 80}, [2]int{46, 87}, [2]int{48, 87})

	// The standing stones of the glade.
	for i := 0; i < 8; i++ {
		a := float64(i)*math.Pi/4 + math.Pi/8
		x := gladeX + int(math.Round(math.Cos(a)*4.6))
		y := gladeY + int(math.Round(math.Sin(a)*3.2))
		if !paths[[2]int{x, y}] {
			set(x, y, tRuinWall)
		}
	}

	// Objects: the old ones, minus what the trails cleared and most of the
	// old southern border, which now opens on the wood.
	var objects []tiledObject
	occupied := map[[2]int]bool{}
	for _, o := range m.Layers[1].Objects {
		x, y := int(o.X)/tile, int(o.Y)/tile
		if cleared[[2]int{x, y}] || (y == worldH-1 && hashF(x, y, 21) < 0.7) {
			continue
		}
		objects = append(objects, o)
		occupied[[2]int{x, y}] = true
	}
	nextID := m.NextObjectID
	for _, s := range mistSteles {
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				occupied[[2]int{s.x + dx, s.y + dy}] = true
			}
		}
		set(s.x, s.y, tMoss)
	}
	add := func(kind string, x, y int, young bool) {
		if occupied[[2]int{x, y}] || paths[[2]int{x, y}] {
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
		if x < 0 || y < worldH || x >= fullW || y >= fullH || occupied[[2]int{x, y}] || paths[[2]int{x, y}] {
			return false
		}
		switch get(x, y) {
		case tWater, tCliff, tRuinWall, tBridge, tPath, tRuinFloor, tSand:
			return false
		}
		return true
	}
	for y := worldH; y < fullH; y++ {
		for _, x := range []int{0, fullW - 1} {
			if free(x, y) {
				add("sapin", x, y, false)
			}
		}
	}
	for x := 0; x < fullW; x++ {
		if free(x, fullH-1) {
			add("sapin", x, fullH-1, false)
		}
	}
	type growth struct {
		kind string
		p    float64
	}
	flora := map[int][]growth{
		tForestFloor: {{"arbre", 0.3}, {"buisson-baies", 0.02}, {"champignon", 0.012}},
		tMistForest:  {{"sapin", 0.2}, {"arbre", 0.12}, {"lanterne-des-brumes", 0.025}, {"champignon", 0.03}, {"buisson-baies", 0.008}},
		tMoss:        {{"lanterne-des-brumes", 0.07}, {"champignon", 0.06}},
	}
	for y := worldH; y < fullH-1; y++ {
		for x := 1; x < fullW-1; x++ {
			if !free(x, y) || glade(x, y) < 0.7 {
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
	// Lanterns ring the glade.
	for i := 0; i < 14; i++ {
		a := float64(i) * 2 * math.Pi / 14
		x := gladeX + int(math.Round(math.Cos(a)*(gladeRX-0.5)))
		y := gladeY + int(math.Round(math.Sin(a)*(gladeRY-0.5)))
		if free(x, y) {
			add("lanterne-des-brumes", x, y, false)
		}
	}

	// Markers: the old ones with the river redrawn to the new south edge,
	// and the new standing stones.
	var markers []tiledObject
	for _, o := range m.Layers[2].Objects {
		if o.Name == "riviere" {
			o = riverLine(o.ID)
		}
		markers = append(markers, o)
	}
	for _, s := range mistSteles {
		markers = append(markers, tiledObject{ID: nextID, Name: "stele", Type: "stele",
			X: float64(s.x * tile), Y: float64(s.y * tile), Width: tile, Height: tile, Visible: true,
			Properties: []tiledProp{{Name: "texte", Type: "string", Value: s.text}}})
		nextID++
	}

	fog := make([]int, fullW*fullH)
	for i, on := range mist {
		if on {
			fog[i] = tMistForest + 1
		}
	}

	m.Width, m.Height = fullW, fullH
	m.NextObjectID = nextID
	m.NextLayerID = 5
	m.Layers = []tiledLayer{
		{ID: 1, Name: "sol", Type: "tilelayer", Width: fullW, Height: fullH, Data: ground, Opacity: 1, Visible: true},
		{ID: 2, Name: "ressources", Type: "objectgroup", DrawOrder: "topdown", Objects: objects, Opacity: 1, Visible: true},
		{ID: 3, Name: "reperes", Type: "objectgroup", DrawOrder: "topdown", Objects: markers, Opacity: 1, Visible: true},
		{ID: 4, Name: "brume", Type: "tilelayer", Width: fullW, Height: fullH, Data: fog, Opacity: 1, Visible: false},
	}
	m.Tilesets = []tiledTileset{terrainTileset()}
	return m
}

func sign(v int) int {
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	}
	return 0
}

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
