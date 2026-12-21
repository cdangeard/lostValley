package main

import (
	"image/color"
	"math/rand"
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

func smooth(t float64) float64 { return t * t * (3 - 2*t) }

type stele struct {
	x, y int
	text string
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
			{ID: tBark, Properties: []tiledProp{blocking}},
			{ID: tHollow, Properties: []tiledProp{biome("orme")}},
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
