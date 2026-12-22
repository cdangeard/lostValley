package main

import (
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
