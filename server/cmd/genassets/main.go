// Command genassets draws the game's art and writes the first valley map.
//
// Everything is drawn procedurally so the repository holds only original art.
// The map it writes is a regular Tiled JSON file: once it exists, edit it in
// Tiled rather than regenerating it (re-running overwrites the file).
//
//	go run ./cmd/genassets -out ../assets
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"math/rand"
	"os"
	"path/filepath"
)

const tile = 16

// Terrain tile indexes (0-based, gid = index + 1).
const (
	tGrass = iota
	tGrassFlowers
	tForestFloor
	tPath
	tWater
	tSand
	tTilled
	tBridge
	tFloor // inside the house
	tWall
	// The wider valley: its own woods, hills, marsh and ruins.
	tDeepForest
	tHill
	tCliff
	tMarsh
	tMoss
	tRuinFloor
	tRuinWall
	tGrassBlue
	// The giant tree's trunk, where the valley's first sleeper makes camp.
	tRoots
	// The Bois des Brumes.
	tMistForest
	// The Grand Orme, the fallen elm: its bark, and the wood inside.
	tBark
	tHollow
	terrainCount
)

// Entity frames in entities.png.
const (
	fTree = iota
	fStump
	fRock
	fRubble
	fGrass
	fGrassCut
	fPlayerDown
	fPlayerLeft
	fPlayerRight
	fPlayerUp
	fBed
	fSoilDry // tilled plot overlays
	fSoilWet
	fSeed // generic growth stages
	fSprout
	fYoung
	fRipeNavet
	fRipeBle
	fRipeFeve
	fRipeNavetLune
	fRipeBleAmbre
	fRipeFeveRonce
	fWithered
	fWeeds
	// Phase 2: creatures of the forest edge.
	fRodent
	fRodentMound // burrowed
	fCrow
	fBramble
	fBeetle
	// Phase 2: buildings, one frame per tile, row by row.
	fWorkshop // 2 × 2: four frames
	fWorkshopTR
	fWorkshopBL
	fWorkshopBR
	fWell
	fRackL // 2 × 1
	fRackR
	fScarecrow
	fFence
	fChest
	// Phase 3: creatures that can be tamed, and their habitats.
	fGoat
	fWolf
	fWolfDown // subdued: lying low
	fOwl
	fPenTL // 2 × 2: four frames
	fPenTR
	fPenBL
	fPenBR
	fDen
	fNestBox
	// Phase 4: villagers.
	fBram
	fYsolde
	fPimprenelle
	// Cooking: new crops, ripe, and the pot.
	fRipeCarotte
	fRipePommeDeTerre
	fRipeTomate
	fRipeFraise
	fRipeCitrouille
	fPot
	// Wild nature: young stages, new species, standing stones.
	fOakSeed
	fOakSprout
	fOakYoung
	fFir
	fFirStump
	fFirSeed
	fFirSprout
	fFirYoung
	fRockPebbles
	fRockSmall
	fGrassTuft
	fReed
	fReedCut
	fReedSeed
	fReedYoung
	fBushSeed
	fBushBare
	fBushBerries
	fMushSmall
	fMush
	fFlowerBud
	fFlower
	fStele
	// The Bois des Brumes: lanternes des brumes, young then grown.
	fLanternSmall
	fLantern
	entityCount
)

func main() {
	out := flag.String("out", "../assets", "assets directory")
	seed := flag.Int64("seed", 7, "random seed")
	flag.Parse()

	rng := rand.New(rand.NewSource(*seed))
	terrain := drawTerrain(rng)
	must(writePNG(filepath.Join(*out, "tiles", "terrain.png"), terrain))
	must(writePNG(filepath.Join(*out, "sprites", "entities.png"), drawEntities(rng)))
	m := buildMap(rng)
	must(writeJSON(filepath.Join(*out, "maps", "valley.json"), m))
	must(writeScenery(*out, m, terrain))
	fmt.Println("assets written to", *out)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

// ---------- drawing helpers ----------

func hex(s string) color.RGBA {
	var r, g, b uint8
	fmt.Sscanf(s, "#%02x%02x%02x", &r, &g, &b)
	return color.RGBA{r, g, b, 255}
}

type rgba = color.RGBA

type canvas struct{ img *image.RGBA }

func (c canvas) px(ox, x, y int, col color.RGBA) {
	if x < 0 || y < 0 || x >= tile || y >= tile {
		return
	}
	c.img.SetRGBA(ox*tile+x, y, col)
}

func (c canvas) fill(ox int, col color.RGBA) {
	for y := 0; y < tile; y++ {
		for x := 0; x < tile; x++ {
			c.px(ox, x, y, col)
		}
	}
}

func (c canvas) speckle(ox int, rng *rand.Rand, n int, cols ...color.RGBA) {
	for i := 0; i < n; i++ {
		c.px(ox, rng.Intn(tile), rng.Intn(tile), cols[rng.Intn(len(cols))])
	}
}

func (c canvas) disc(ox int, cx, cy, r float64, col color.RGBA) {
	for y := 0; y < tile; y++ {
		for x := 0; x < tile; x++ {
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			if dx*dx+dy*dy <= r*r {
				c.px(ox, x, y, col)
			}
		}
	}
}

func (c canvas) rect(ox, x0, y0, w, h int, col color.RGBA) {
	for y := y0; y < y0+h; y++ {
		for x := x0; x < x0+w; x++ {
			c.px(ox, x, y, col)
		}
	}
}

// ---------- terrain ----------

func drawTerrain(rng *rand.Rand) image.Image {
	c := canvas{image.NewRGBA(image.Rect(0, 0, tile*terrainCount, tile))}
	grass, grassD, grassL := hex("#5f9e4a"), hex("#4f8a3e"), hex("#78b55a")

	c.fill(tGrass, grass)
	c.speckle(tGrass, rng, 28, grassD, grassL)

	c.fill(tGrassFlowers, grass)
	c.speckle(tGrassFlowers, rng, 20, grassD, grassL)
	for _, p := range [][2]int{{3, 4}, {11, 3}, {7, 10}, {13, 12}} {
		c.px(tGrassFlowers, p[0], p[1], hex("#f3e7a1"))
		c.px(tGrassFlowers, p[0]+1, p[1], hex("#e9a3c9"))
	}

	c.fill(tForestFloor, hex("#3f6b35"))
	c.speckle(tForestFloor, rng, 40, hex("#355c2d"), hex("#4b7a3c"), hex("#6b5a3a"))

	c.fill(tPath, hex("#b99764"))
	c.speckle(tPath, rng, 30, hex("#a5844f"), hex("#c9a877"))

	c.fill(tWater, hex("#3d7fb8"))
	for i := 0; i < 5; i++ {
		y, x := rng.Intn(tile), rng.Intn(tile-4)
		c.rect(tWater, x, y, 4, 1, hex("#6aa6d6"))
	}

	c.fill(tSand, hex("#d9c48e"))
	c.speckle(tSand, rng, 24, hex("#cbb37a"), hex("#e6d6a6"))

	c.fill(tTilled, hex("#7a5434"))
	for y := 1; y < tile; y += 4 {
		c.rect(tTilled, 0, y, tile, 1, hex("#5e3f25"))
	}

	c.fill(tBridge, hex("#8a6239"))
	for x := 0; x < tile; x += 4 {
		c.rect(tBridge, x, 0, 1, tile, hex("#6b4a2a"))
	}
	c.rect(tBridge, 0, 0, tile, 1, hex("#5a3d22"))
	c.rect(tBridge, 0, tile-1, tile, 1, hex("#5a3d22"))

	// Phase 1 tiles use their own random source so older tiles stay identical.
	r2 := rand.New(rand.NewSource(101))
	c.fill(tFloor, hex("#a77b4f"))
	for y := 3; y < tile; y += 4 {
		c.rect(tFloor, 0, y, tile, 1, hex("#8d6440"))
	}
	c.speckle(tFloor, r2, 10, hex("#b88a5c"))

	c.fill(tWall, hex("#6b4a2f"))
	for y := 0; y < tile; y += 5 {
		c.rect(tWall, 0, y, tile, 1, hex("#4e3521"))
	}
	c.rect(tWall, 0, 0, tile, 2, hex("#8f3f2e")) // a strip of roof
	c.speckle(tWall, r2, 8, hex("#7d5838"))
	drawWildTerrain(c)
	drawRoots(c)
	drawMistTerrain(c)
	drawElmTerrain(c)
	return c.img
}

// ---------- entities ----------

func drawEntities(rng *rand.Rand) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, tile*entityCount, tile))
	// The first art drew 18 numbers here before the map was built: keep
	// taking them, or every tree of the valley would move.
	for i := 0; i < 9; i++ {
		rng.Intn(2)
		rng.Intn(6)
	}
	drawIcons(img)
	return img
}

// ---------- map ----------

type tiledProp struct {
	Name  string `json:"name"`
	Type  string `json:"type"`
	Value any    `json:"value"`
}

type tiledObject struct {
	ID         int         `json:"id"`
	Name       string      `json:"name"`
	Type       string      `json:"type"`
	X          float64     `json:"x"`
	Y          float64     `json:"y"`
	Width      float64     `json:"width"`
	Height     float64     `json:"height"`
	Rotation   float64     `json:"rotation"`
	Visible    bool        `json:"visible"`
	Point      bool        `json:"point,omitempty"`
	Polyline   []tiledPt   `json:"polyline,omitempty"`
	Properties []tiledProp `json:"properties,omitempty"`
}

type tiledPt struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type tiledLayer struct {
	ID        int           `json:"id"`
	Name      string        `json:"name"`
	Type      string        `json:"type"`
	Width     int           `json:"width,omitempty"`
	Height    int           `json:"height,omitempty"`
	Data      []int         `json:"data,omitempty"`
	Objects   []tiledObject `json:"objects,omitempty"`
	DrawOrder string        `json:"draworder,omitempty"`
	Opacity   float64       `json:"opacity"`
	Visible   bool          `json:"visible"`
	X         int           `json:"x"`
	Y         int           `json:"y"`
}

type tiledTile struct {
	ID         int         `json:"id"`
	Properties []tiledProp `json:"properties"`
}

type tiledTileset struct {
	FirstGID    int         `json:"firstgid"`
	Name        string      `json:"name"`
	Image       string      `json:"image"`
	ImageWidth  int         `json:"imagewidth"`
	ImageHeight int         `json:"imageheight"`
	TileWidth   int         `json:"tilewidth"`
	TileHeight  int         `json:"tileheight"`
	TileCount   int         `json:"tilecount"`
	Columns     int         `json:"columns"`
	Margin      int         `json:"margin"`
	Spacing     int         `json:"spacing"`
	Tiles       []tiledTile `json:"tiles"`
}

type tiledMap struct {
	Type         string         `json:"type"`
	Version      string         `json:"version"`
	TiledVersion string         `json:"tiledversion"`
	Orientation  string         `json:"orientation"`
	RenderOrder  string         `json:"renderorder"`
	Width        int            `json:"width"`
	Height       int            `json:"height"`
	TileWidth    int            `json:"tilewidth"`
	TileHeight   int            `json:"tileheight"`
	Infinite     bool           `json:"infinite"`
	NextLayerID  int            `json:"nextlayerid"`
	NextObjectID int            `json:"nextobjectid"`
	Layers       []tiledLayer   `json:"layers"`
	Tilesets     []tiledTileset `json:"tilesets"`
}

// The first valley, 48 × 32. The land west of its river stays in the top-left
// corner of the valley (see valley.go) so that saved farms keep their place.
const (
	mapW = 48
	mapH = 32

	houseX, houseY, houseW, houseH = 4, 9, 6, 5
	houseDoorX                     = 7
	// The giant tree's trunk (blocking), the bed at its foot, the chest
	// tucked between its roots.
	giantX, giantY, giantW, giantH = 5, 10, 3, 2
	bedX, bedY                     = 5, 12
	chestX, chestY                 = 8, 11
	// The domain at the start: 12 × 12 tiles around the house.
	domainX, domainY, domainW, domainH = 2, 8, 12, 12
)

func buildMap(rng *rand.Rand) tiledMap {
	return shapeValley(firstValley(rng))
}

// firstValley builds the valley of the first phases. Its random draws must
// stay the same so that the farm and its resources keep their IDs.
func firstValley(rng *rand.Rand) tiledMap {
	ground := make([]int, mapW*mapH)
	set := func(x, y, t int) {
		if x >= 0 && y >= 0 && x < mapW && y < mapH {
			ground[y*mapW+x] = t + 1
		}
	}
	get := func(x, y int) int { return ground[y*mapW+x] - 1 }

	// Meadow everywhere, with a few flowers.
	for y := 0; y < mapH; y++ {
		for x := 0; x < mapW; x++ {
			t := tGrass
			if rng.Float64() < 0.08 {
				t = tGrassFlowers
			}
			set(x, y, t)
		}
	}
	// Forest edge to the north (Sylve d'Orme-Creux), ragged border.
	for x := 0; x < mapW; x++ {
		depth := 5 + rng.Intn(3)
		for y := 0; y < depth; y++ {
			set(x, y, tForestFloor)
		}
	}
	// River running north to south, meandering, with sandy banks.
	riverX := 31
	for y := 0; y < mapH; y++ {
		if y%5 == 0 {
			riverX += rng.Intn(3) - 1
		}
		set(riverX-2, y, tSand)
		set(riverX+3, y, tSand)
		for dx := -1; dx <= 2; dx++ {
			set(riverX+dx, y, tWater)
		}
	}
	// A path from the house east to a bridge across the river.
	pathY := 17
	for x := houseDoorX; x < mapW-2; x++ {
		if get(x, pathY) == tWater {
			set(x, pathY, tBridge)
			set(x, pathY+1, tBridge)
			continue
		}
		set(x, pathY, tPath)
		set(x, pathY+1, tPath)
	}
	// A path north to the forest edge.
	for y := 7; y < pathY; y++ {
		set(13, y, tPath)
	}
	// The house: wooden walls, a floor, a door to the south and a bed.
	for y := houseY; y < houseY+houseH; y++ {
		for x := houseX; x < houseX+houseW; x++ {
			edge := x == houseX || y == houseY || x == houseX+houseW-1 || y == houseY+houseH-1
			if edge {
				set(x, y, tWall)
			} else {
				set(x, y, tFloor)
			}
		}
	}
	set(houseDoorX, houseY+houseH-1, tFloor)
	for y := houseY + houseH; y < pathY; y++ {
		set(houseDoorX, y, tPath)
	}

	var objects []tiledObject
	nextID := 1
	occupied := map[[2]int]bool{}
	add := func(kind string, x, y int) {
		if occupied[[2]int{x, y}] {
			return
		}
		occupied[[2]int{x, y}] = true
		objects = append(objects, tiledObject{
			ID: nextID, Type: kind, X: float64(x * tile), Y: float64(y * tile),
			Width: tile, Height: tile, Visible: true,
		})
		nextID++
	}
	free := func(x, y int) bool {
		if x < 1 || y < 1 || x >= mapW-1 || y >= mapH-1 || occupied[[2]int{x, y}] {
			return false
		}
		t := get(x, y)
		return t == tGrass || t == tGrassFlowers || t == tForestFloor
	}

	// Border of trees all around so nobody walks off the map.
	for x := 0; x < mapW; x++ {
		if get(x, 0) != tWater {
			add("arbre", x, 0)
		}
		if get(x, mapH-1) != tWater {
			add("arbre", x, mapH-1)
		}
	}
	for y := 1; y < mapH-1; y++ {
		add("arbre", 0, y)
		add("arbre", mapW-1, y)
	}
	// Dense trees in the forest, sparse ones in the meadow.
	for y := 1; y < mapH-1; y++ {
		for x := 1; x < mapW-1; x++ {
			if !free(x, y) {
				continue
			}
			p := 0.025
			if get(x, y) == tForestFloor {
				p = 0.45
			}
			if rng.Float64() < p {
				add("arbre", x, y)
			}
		}
	}
	// Rocks cluster east of the river.
	for i := 0; i < 28; i++ {
		x, y := 36+rng.Intn(10), 8+rng.Intn(22)
		if free(x, y) {
			add("rocher", x, y)
		}
	}
	// Tall grass patches around the meadow.
	for i := 0; i < 14; i++ {
		cx, cy := 3+rng.Intn(26), 9+rng.Intn(20)
		for j := 0; j < 4; j++ {
			x, y := cx+rng.Intn(3)-1, cy+rng.Intn(3)-1
			if free(x, y) && (x < 9 || x > 17 || y < 15 || y > 25) {
				add("herbes", x, y)
			}
		}
	}

	// No house any more: the old one's ground turns back to meadow around
	// the giant tree, with the bed and the chest at its foot. Done after the
	// objects so that their random draws, and so their IDs, stay the same.
	for y := houseY; y < houseY+houseH; y++ {
		for x := houseX; x < houseX+houseW; x++ {
			set(x, y, tGrass)
		}
	}
	for y := giantY; y < giantY+giantH; y++ {
		for x := giantX; x < giantX+giantW; x++ {
			set(x, y, tRoots)
		}
	}
	for y := giantY + giantH; y < houseY+houseH; y++ {
		set(houseDoorX, y, tPath) // a trodden track down to the road
	}
	for y := 0; y < mapH; y++ {
		for x := 0; x < mapW; x++ {
			if get(x, y) == tWater {
				riverTiles[[2]int{x, y}] = true
			}
		}
	}

	spawn := tiledObject{ID: nextID, Name: "apparition", Type: "apparition",
		X: 13 * tile, Y: 15 * tile, Width: tile, Height: tile, Visible: true}
	nextID++
	bed := tiledObject{ID: nextID, Name: "lit", Type: "lit",
		X: bedX * tile, Y: bedY * tile, Width: tile, Height: tile, Visible: true}
	nextID++
	chest := tiledObject{ID: nextID, Name: "coffre", Type: "coffre",
		X: chestX * tile, Y: chestY * tile, Width: tile, Height: tile, Visible: true}
	nextID++
	giant := tiledObject{ID: nextID, Name: "arbre-geant", Type: "arbre-geant",
		X: giantX * tile, Y: giantY * tile, Width: giantW * tile, Height: giantH * tile, Visible: true}
	nextID++
	domain := tiledObject{ID: nextID, Name: "domaine", Type: "domaine",
		X: domainX * tile, Y: domainY * tile, Width: domainW * tile, Height: domainH * tile, Visible: true}
	nextID++

	blocking := tiledProp{Name: "bloquant", Type: "bool", Value: true}
	cultivable := tiledProp{Name: "cultivable", Type: "bool", Value: true}
	return tiledMap{
		Type: "map", Version: "1.10", TiledVersion: "1.10.2",
		Orientation: "orthogonal", RenderOrder: "right-down",
		Width: mapW, Height: mapH, TileWidth: tile, TileHeight: tile,
		NextLayerID: 4, NextObjectID: nextID,
		Layers: []tiledLayer{
			{ID: 1, Name: "sol", Type: "tilelayer", Width: mapW, Height: mapH, Data: ground, Opacity: 1, Visible: true},
			{ID: 2, Name: "ressources", Type: "objectgroup", DrawOrder: "topdown", Objects: objects, Opacity: 1, Visible: true},
			{ID: 3, Name: "reperes", Type: "objectgroup", DrawOrder: "topdown", Objects: []tiledObject{spawn, bed, chest, giant, domain}, Opacity: 1, Visible: true},
		},
		Tilesets: []tiledTileset{{
			FirstGID: 1, Name: "terrain", Image: "../tiles/terrain.png",
			ImageWidth: tile * terrainCount, ImageHeight: tile,
			TileWidth: tile, TileHeight: tile, TileCount: terrainCount, Columns: terrainCount,
			Tiles: []tiledTile{
				{ID: tGrass, Properties: []tiledProp{cultivable}},
				{ID: tGrassFlowers, Properties: []tiledProp{cultivable}},
				{ID: tForestFloor, Properties: []tiledProp{{Name: "lisiere", Type: "bool", Value: true}}},
				{ID: tWater, Properties: []tiledProp{blocking, {Name: "eau", Type: "bool", Value: true}}},
				{ID: tTilled, Properties: []tiledProp{cultivable}},
				{ID: tWall, Properties: []tiledProp{blocking}},
			},
		}},
	}
}

// ---------- output ----------

func writePNG(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// flat stores an image with at most 256 colours as a palette image, a
// fraction of the size; others are kept as they are.
func flat(img image.Image) image.Image {
	b := img.Bounds()
	index := map[color.NRGBA]uint8{}
	var pal color.Palette
	out := image.NewPaletted(b, nil)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			i, ok := index[c]
			if !ok {
				if len(pal) == 256 {
					return img
				}
				i = uint8(len(pal))
				index[c] = i
				pal = append(pal, c)
			}
			out.SetColorIndex(x, y, i)
		}
	}
	out.Palette = pal
	return out
}

func writeJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}
