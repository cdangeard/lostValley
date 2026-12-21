package main

import (
	"image"
	"image/color"
	"math"
	"path/filepath"
)

// The scenery and the sprites the client draws over the tile map:
//
//   - tiles/ground.png, ground-automne.png, ground-hiver.png: the whole
//     valley's ground painted pixel by pixel (ground.go), with see-through
//     water so the animated water shows underneath;
//   - tiles/river-mask.png: where the water flows (the river, fading into
//     the pond), so the client scrolls the current only there;
//   - tiles/water.png, pond.png, ripples.png, clouds.png: seamless textures
//     the client scrolls;
//   - sprites/trees.png, giant-tree.png (trees.go), things.png (things.go,
//     crops.go), buildings.png (houses.go), people.png (people.go),
//     beasts.png (beasts.go) and tools.png (effects.go).
//
// The tile map keeps the game's logic; none of this changes what blocks.

// riverTiles are the water tiles of the river (not the pond or the marsh).
var riverTiles = map[[2]int]bool{}

// Frames of trees.png.
const (
	treeW, treeH         = 64, 80
	treeFootX, treeFootY = 32, 75
)

const (
	giantImgW, giantImgH   = 208, 208
	giantFootX, giantFootY = 104, 196
)

func writeScenery(out string, m tiledMap, terrain image.Image) error {
	g := readGround(m)
	files := map[string]image.Image{
		"tiles/ground.png":         flat(drawGround(g, terrain, lookGreen)),
		"tiles/ground-automne.png": flat(drawGround(g, terrain, lookAutumn)),
		"tiles/ground-hiver.png":   flat(drawGround(g, terrain, lookWinter)),
		"tiles/river-mask.png":     drawCurrent(g),
		"tiles/water.png":          drawWaterTexture(11, false),
		"tiles/pond.png":           drawWaterTexture(12, true),
		"tiles/ripples.png":        drawRipples(13),
		"tiles/mist.png":           drawMistWisps(14),
		"sprites/trees.png":        flat(drawTrees()),
		"sprites/people.png":       drawPeople(),
		"sprites/beasts.png":       drawBeasts(),
		"sprites/things.png":       flat(drawThings()),
		"sprites/tools.png":        drawTools(),
		"tiles/clouds.png":         flat(drawClouds(15)),
		"sprites/buildings.png":    drawHouses(),
		"sprites/giant-tree.png":   drawGiantTree(),
	}
	for name, img := range files {
		if err := writePNG(filepath.Join(out, name), img); err != nil {
			return err
		}
	}
	return nil
}

// ---------- noise ----------

func hashU(x, y, seed int) uint32 {
	h := uint32(x)*374761393 + uint32(y)*668265263 + uint32(seed)*2246822519
	h = (h ^ (h >> 13)) * 1274126177
	return h ^ (h >> 16)
}

// hashF is white noise in [0, 1).
func hashF(x, y, seed int) float64 { return float64(hashU(x, y, seed)&0xffffff) / (1 << 24) }

// vnoise is smooth value noise in [0, 1); with period > 0 it wraps.
func vnoise(x, y float64, seed, period int) float64 {
	x0, y0 := int(math.Floor(x)), int(math.Floor(y))
	tx, ty := smooth(x-float64(x0)), smooth(y-float64(y0))
	v := func(i, j int) float64 {
		if period > 0 {
			i, j = ((i%period)+period)%period, ((j%period)+period)%period
		}
		return hashF(i, j, seed)
	}
	a := v(x0, y0)*(1-tx) + v(x0+1, y0)*tx
	b := v(x0, y0+1)*(1-tx) + v(x0+1, y0+1)*tx
	return a*(1-ty) + b*ty
}

// fbm sums octaves of value noise; scale is the size of the biggest blobs.
func fbm(x, y, scale float64, seed, octaves int) float64 {
	sum, amp, norm := 0.0, 1.0, 0.0
	for o := 0; o < octaves; o++ {
		sum += amp * vnoise(x/scale, y/scale, seed+o*97, 0)
		norm += amp
		amp *= 0.5
		scale /= 2
	}
	return sum / norm
}

var bayer4 = [16]float64{0, 8, 2, 10, 12, 4, 14, 6, 3, 11, 1, 9, 15, 7, 13, 5}

// shade picks a colour of the ramp for v in [0, 1], dithered so that
// gradients stay pixel art.
func shade(ramp []color.RGBA, v float64, x, y int) color.RGBA {
	d := (bayer4[(y&3)*4+(x&3)]+0.5)/16 - 0.5
	i := int(math.Floor(v*float64(len(ramp)) + d*0.9))
	return ramp[max(0, min(len(ramp)-1, i))]
}

func hexes(s ...string) []color.RGBA {
	out := make([]color.RGBA, len(s))
	for i, h := range s {
		out[i] = hex(h)
	}
	return out
}

func mul(c color.RGBA, f float64) color.RGBA {
	k := func(v uint8) uint8 { return uint8(max(0, min(255, float64(v)*f))) }
	return color.RGBA{k(c.R), k(c.G), k(c.B), c.A}
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	k := func(x, y uint8) uint8 { return uint8(float64(x)*(1-t) + float64(y)*t) }
	return color.RGBA{k(a.R, b.R), k(a.G, b.G), k(a.B, b.B), 255}
}

// riverLine is a polyline marker along the river's middle, from the north
// edge to the south one, for things that float down it.
func riverLine(id int) tiledObject {
	var pts []tiledPt
	lastX := -1.0
	for y := 0; y < fullH; y++ {
		sum, n := 0, 0
		for x := 0; x < fullW; x++ {
			if riverTiles[[2]int{x, y}] {
				sum += x
				n++
			}
		}
		if n == 0 {
			continue // the pond: the line goes straight across
		}
		cx := (float64(sum)/float64(n) + 0.5) * tile
		if y%2 == 0 || y == fullH-1 || math.Abs(cx-lastX) > 1 {
			pts = append(pts, tiledPt{X: cx, Y: (float64(y) + 0.5) * tile})
			lastX = cx
		}
	}
	pts[0].Y = 0
	pts[len(pts)-1].Y = fullH * tile
	return tiledObject{ID: id, Name: "riviere", Type: "riviere", Visible: true, Polyline: pts}
}

// ---------- water ----------

// drawWaterTexture draws a seamless 64 × 64 water texture: long streaks
// along the current for the river, round swirls for the still pond.
func drawWaterTexture(seed int, still bool) image.Image {
	const S = 64
	img := image.NewNRGBA(image.Rect(0, 0, S, S))
	ramp := hexes("#235a8c", "#2b6a9c", "#3379aa", "#3d89b6", "#4d9bc2", "#6ab2d0")
	if still {
		ramp = hexes("#255a78", "#2b6884", "#337690", "#3d859a", "#4c96a6", "#68acb4")
	}
	for y := 0; y < S; y++ {
		for x := 0; x < S; x++ {
			// River: cells 8 wide and 21 tall, streaks along the current.
			a := periodic(float64(x)/8, float64(y)/21.33, seed, 8, 3)
			if still {
				a = 0.5 + 0.45*(periodic(float64(x)/8, float64(y)/8, seed, 8, 8)-0.5)
			}
			b := periodic(float64(x)/(S/16.0), float64(y)/(S/8.0), seed+1, 16, 8)
			c := band(ramp, 0.18+0.62*a+0.18*(b-0.5))
			img.SetNRGBA(x, y, color.NRGBA{c.R, c.G, c.B, 255})
		}
	}
	return img
}

// periodic is value noise that wraps every pw × ph cells.
func periodic(x, y float64, seed, pw, ph int) float64 {
	x0, y0 := int(math.Floor(x)), int(math.Floor(y))
	tx, ty := smooth(x-float64(x0)), smooth(y-float64(y0))
	v := func(i, j int) float64 {
		return hashF(((i%pw)+pw)%pw, ((j%ph)+ph)%ph, seed)
	}
	a := v(x0, y0)*(1-tx) + v(x0+1, y0)*tx
	b := v(x0, y0+1)*(1-tx) + v(x0+1, y0+1)*tx
	return a*(1-ty) + b*ty
}

// drawRipples draws light glints, little arcs, on a transparent 64 × 64
// texture that wraps.
func drawRipples(seed int) image.Image {
	const S = 64
	img := image.NewNRGBA(image.Rect(0, 0, S, S))
	put := func(x, y int, a uint8) {
		img.SetNRGBA(((x%S)+S)%S, ((y%S)+S)%S, color.NRGBA{0xd4, 0xec, 0xf8, a})
	}
	for i := 0; i < 22; i++ {
		x, y := int(hashU(i, 0, seed)%S), int(hashU(i, 1, seed)%S)
		l := 3 + int(hashU(i, 2, seed)%5)
		a := uint8(110 + hashU(i, 3, seed)%110)
		for k := 0; k < l; k++ {
			dy := 0
			if k == 0 || k == l-1 {
				dy = -1 // an arc, its ends curling up
			}
			put(x+k, y+dy, a)
		}
		if l > 5 {
			put(x+l/2, y+1, a/2)
		}
	}
	return img
}

// ---------- trees ----------

// worley returns the distances to the nearest and second nearest points of
// a jittered grid, and the nearest point.
func worley(x, y, cell float64, seed int) (d1, d2, px, py float64) {
	d1, d2 = 1e9, 1e9
	gx, gy := int(math.Floor(x/cell)), int(math.Floor(y/cell))
	for j := gy - 1; j <= gy+1; j++ {
		for i := gx - 1; i <= gx+1; i++ {
			qx := (float64(i) + 0.15 + 0.7*hashF(i, j, seed+21)) * cell
			qy := (float64(j) + 0.15 + 0.7*hashF(i, j, seed+22)) * cell
			d := math.Hypot(x-qx, y-qy)
			if d < d1 {
				d2, d1, px, py = d1, d, qx, qy
			} else if d < d2 {
				d2 = d
			}
		}
	}
	return
}
