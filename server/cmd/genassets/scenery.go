package main

import (
	"image"
	"image/color"
	"math"
	"path/filepath"
)

// The scenery the client draws over the tile map:
//
//   - tiles/ground.png: the whole valley's ground painted pixel by pixel,
//     with wavy borders between kinds of ground, shaded cliffs and banks,
//     and see-through water so the animated water shows underneath;
//   - tiles/river-mask.png: where the water flows (the river, fading into
//     the pond), so the client scrolls the current only there;
//   - tiles/water.png, tiles/pond.png, tiles/ripples.png: seamless water
//     textures the client scrolls;
//   - sprites/trees.png: big shaded trees, 48 × 64 frames, trunk foot at
//     (24, 60): oaks (3 grown, 1 young), firs (2 grown, 1 young);
//   - sprites/giant-tree.png: the giant tree of the first camp.
//
// The tile map keeps the game's logic; none of this changes what blocks.

// riverTiles are the water tiles of the river (not the pond or the marsh).
var riverTiles = map[[2]int]bool{}

// Frames of trees.png.
const (
	treeW, treeH         = 48, 64
	treeFootX, treeFootY = 24, 60
)

const (
	giantImgW, giantImgH   = 208, 208
	giantFootX, giantFootY = 104, 196
)

func writeScenery(out string, m tiledMap, terrain image.Image) error {
	ground, mask := drawGround(m, terrain)
	files := map[string]image.Image{
		"tiles/ground.png":       ground,
		"tiles/river-mask.png":   mask,
		"tiles/water.png":        drawWaterTexture(11, false),
		"tiles/pond.png":         drawWaterTexture(12, true),
		"tiles/ripples.png":      drawRipples(13),
		"tiles/mist.png":         drawMistWisps(14),
		"sprites/trees.png":      drawTrees(),
		"sprites/giant-tree.png": drawGiantTree(),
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

// ---------- ground ----------

var (
	rampGrass  = hexes("#3d7436", "#4a8a3e", "#58994a", "#67a752", "#7cb95e", "#93c96c")
	rampForest = hexes("#24411f", "#2d4f27", "#365e2e", "#406c35", "#4c7a3c")
	rampDeep   = hexes("#1a3119", "#20391d", "#284623", "#30532a", "#3a5f31")
	rampPath   = hexes("#86683f", "#977649", "#a88553", "#b9975f", "#c8a872")
	rampSand   = hexes("#b89f68", "#c7af77", "#d5be86", "#e0cc98", "#eadcae")
	rampMarsh  = hexes("#3f5a2c", "#4a6634", "#55723c", "#627f45", "#708c4f")
	rampMoss   = hexes("#4a7530", "#56853a", "#629443", "#72a34d", "#86b45b")
	rampMist   = hexes("#24352b", "#2b3e32", "#33493a", "#3c5443", "#486050")
	rampHill   = hexes("#76704f", "#857d5c", "#958c69", "#a39977", "#b3aa88")
	rampRock   = hexes("#3f3c37", "#4e4a44", "#5f5a52", "#716b61", "#857e72", "#9a9384", "#b0a998")
	litter     = hexes("#6b5232", "#5a4a30", "#7a6038", "#4d3f28")
	flowersY   = hexes("#f3e7a1", "#f6f1d8", "#e9a3c9", "#f2c14e")
	flowersB   = hexes("#8fb8f0", "#b49ae6", "#d6e6fb", "#9a7fd6")
)

func grassy(t int) bool {
	return t == tGrass || t == tGrassFlowers || t == tGrassBlue || t == tRoots
}

// rigid ground keeps its square edges: built or worked by hand.
func rigid(t int) bool {
	switch t {
	case tBridge, tTilled, tFloor, tWall, tRuinFloor, tRuinWall:
		return true
	}
	return false
}

// drawGround paints the valley and the mask of flowing water.
func drawGround(m tiledMap, terrain image.Image) (*image.NRGBA, *image.NRGBA) {
	w, h := m.Width, m.Height
	data := m.Layers[0].Data
	tileAt := func(x, y int) int {
		x, y = max(0, min(w-1, x)), max(0, min(h-1, y))
		return data[y*w+x] - 1
	}
	W, H := w*tile, h*tile

	// Each pixel's kind of ground: the kinds of the nearby tiles vote, each
	// weighed by its distance (a Gaussian half a tile wide), from a point
	// nudged by noise. Stair steps round off into curves, and meadows, woods
	// and banks meet along soft, wandering lines. Built ground keeps its
	// square edges.
	ter := make([]int8, W*H)
	var score [terrainCount]float64
	for py := 0; py < H; py++ {
		for px := 0; px < W; px++ {
			own := tileAt(px/tile, py/tile)
			if rigid(own) {
				ter[py*W+px] = int8(own)
				continue
			}
			fx, fy := float64(px)+0.5, float64(py)+0.5
			fx += (fbm(fx, fy, 20, 1, 3) - 0.5) * 9
			fy += (fbm(fx, fy, 20, 2, 3) - 0.5) * 9
			gx, gy := fx/tile-0.5, fy/tile-0.5 // in tile-centre units
			for i := range score {
				score[i] = 0
			}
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
			ter[py*W+px] = int8(best)
		}
	}
	at := func(x, y int) int {
		x, y = max(0, min(W-1, x)), max(0, min(H-1, y))
		return int(ter[y*W+x])
	}
	isWater := func(x, y int) bool { return at(x, y) == tWater }

	img := image.NewNRGBA(image.Rect(0, 0, W, H))
	set := func(x, y int, c color.RGBA, a uint8) {
		img.SetNRGBA(x, y, color.NRGBA{c.R, c.G, c.B, a})
	}
	for py := 0; py < H; py++ {
		for px := 0; px < W; px++ {
			t := at(px, py)
			fx, fy := float64(px), float64(py)
			// Broad light and dark patches, like clouds of a summer day.
			light := 0.93 + 0.14*fbm(fx, fy, 90, 3, 2)
			v := fbm(fx, fy, 26, 4, 4)
			clump := vnoise(fx/3, fy/3, 5, 0)
			r := hashF(px, py, 6)
			var c color.RGBA
			switch t {
			case tWater:
				// Shallows: foam on the shore line, then sand seen through
				// the water, then clear.
				d := 4
				for k := 1; k < 4 && d == 4; k++ {
					if !isWater(px-k, py) || !isWater(px+k, py) || !isWater(px, py-k) || !isWater(px, py+k) {
						d = k
					}
				}
				var a float64
				switch d {
				case 1:
					c, a = hex("#d9ece6"), 0.55
					if hashF(px, py, 7) < 0.35 {
						c, a = hex("#b9a678"), 0.6
					}
				case 2:
					c, a = hex("#a89a6a"), 0.38
				case 3:
					c, a = hex("#6f8a6a"), 0.2
				}
				// Under a bridge or a cliff the water is in shade.
				for k := 1; k <= 5; k++ {
					if u := at(px, py-k); u == tBridge || u == tCliff {
						c, a = hex("#0e2238"), 0.5-0.08*float64(k)
						break
					}
				}
				set(px, py, c, uint8(a*255))
				continue
			case tGrass, tGrassFlowers, tGrassBlue, tRoots:
				c = shade(rampGrass, 0.12+0.7*v+0.25*(clump-0.5), px, py)
				if r < 0.045 { // a blade catching the light, its shadow below
					c = rampGrass[min(len(rampGrass)-1, 4+int(r*40))]
				} else if hashF(px, py-1, 6) < 0.045 {
					c = rampGrass[1]
				}
				dense := map[int]float64{tGrass: 0.002, tGrassFlowers: 0.03, tGrassBlue: 0.025, tRoots: 0.002}[t]
				if hashF(px, py, 8) < dense*(0.4+1.4*fbm(fx, fy, 30, 9, 2)) {
					pal := flowersY
					if t == tGrassBlue {
						pal = flowersB
					}
					c = pal[hashU(px, py, 10)%uint32(len(pal))]
				}
			case tForestFloor:
				c = shade(rampForest, 0.15+0.7*v+0.3*(clump-0.5), px, py)
				if r < 0.07 {
					c = litter[hashU(px, py, 11)%4]
				}
			case tMistForest:
				c = shade(rampMist, 0.15+0.7*v+0.3*(clump-0.5), px, py)
				if r < 0.08 {
					c = mix(litter[hashU(px, py, 11)%4], hex("#8a9a96"), 0.35)
				}
			case tDeepForest:
				c = shade(rampDeep, 0.15+0.7*v+0.3*(clump-0.5), px, py)
				if r < 0.09 {
					c = mul(litter[hashU(px, py, 11)%4], 0.8)
				}
			case tPath:
				c = shade(rampPath, 0.2+0.6*v+0.3*(clump-0.5), px, py)
				if r < 0.02 {
					c = hex("#c9c1ad")
				} else if hashF(px-1, py-1, 6) < 0.02 {
					c = hex("#6e5a3e")
				}
			case tSand:
				c = shade(rampSand, 0.2+0.6*v+0.2*(clump-0.5), px, py)
				if r < 0.015 {
					c = hex("#f2e8c8")
				}
			case tMarsh:
				c = shade(rampMarsh, 0.15+0.7*v+0.3*(clump-0.5), px, py)
				if p := fbm(fx, fy, 9, 12, 2); p > 0.68 {
					c = hex("#3f6a74")
					if p > 0.72 && hashF(px, py, 13) < 0.2 {
						c = hex("#79a6b0")
					}
				} else if r < 0.06 {
					c = hex("#8a8a4a")
				}
			case tMoss:
				c = shade(rampMoss, 0.15+0.7*v+0.3*(clump-0.5), px, py)
				if r < 0.012 {
					c = hex("#eef6d8")
				}
			case tHill:
				c = shade(rampHill, 0.15+0.7*v+0.3*(clump-0.5), px, py)
				if r < 0.04 {
					c = hexes("#7f8287", "#9a9ca0", "#6a6c70")[hashU(px, py, 14)%3]
				} else if r < 0.08 {
					c = hex("#7d8a52") // dry tufts
				}
			case tCliff:
				// Layered rock lit from above: a pale rim on top, a dark face
				// toward the foot.
				top, foot := 9, 9
				for k := 1; k <= 8; k++ {
					if top == 9 && at(px, py-k) != tCliff {
						top = k
					}
					if foot == 9 && at(px, py+k) != tCliff {
						foot = k
					}
				}
				strata := vnoise(fx/9, fy/2.5, 15, 0)
				cv := 0.35 + 0.35*strata + 0.15*(clump-0.5)
				if top <= 3 {
					cv = 0.85 + 0.05*float64(3-top)
				} else if foot <= 6 {
					cv -= 0.07 * float64(7-foot)
				}
				c = shade(rampRock, cv, px, py)
				if top <= 1 && hashF(px, py, 16) < 0.5 {
					c = rampHill[2]
				}
			default:
				tc := terrain.At(t*tile+px%tile, py%tile)
				r8, g8, b8, _ := tc.RGBA()
				c = color.RGBA{uint8(r8 >> 8), uint8(g8 >> 8), uint8(b8 >> 8), 255}
				if t == tRuinFloor && fbm(fx, fy, 12, 17, 2) > 0.6 && r < 0.5 {
					c = shade(rampMoss, v, px, py) // grass in the cracks
				}
			}
			// Relief at the borders: grass overhangs paths and sand, cliffs
			// and walls throw a shadow on what lies below them.
			if !grassy(t) && t != tCliff && t != tForestFloor && t != tDeepForest && t != tMistForest && !rigid(t) && grassy(at(px, py-1)) {
				c = mul(c, 0.8)
			}
			if t != tCliff && t != tRuinWall {
				for k := 1; k <= 5; k++ {
					if u := at(px, py-k); u == tCliff || u == tRuinWall {
						c = mul(c, 0.62+0.07*float64(k))
						break
					}
				}
			}
			if grassy(t) && !grassy(at(px, py+1)) && at(px, py+1) != tWater && at(px, py+1) != tForestFloor && at(px, py+1) != tMistForest {
				c = rampGrass[len(rampGrass)-1]
			}
			set(px, py, mul(c, light), 255)
		}
	}

	// The current: full on the river, fading into the pond around its mouths.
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
	return img, mask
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
	ramp := hexes("#1f4f7c", "#265d8e", "#2d6aa0", "#3577ad", "#4386bb", "#5898c8")
	if still {
		ramp = hexes("#1f4d6e", "#25597a", "#2c6686", "#347292", "#407f9c", "#5592aa")
	}
	for y := 0; y < S; y++ {
		for x := 0; x < S; x++ {
			// River: cells 8 wide and 21 tall, streaks along the current.
			a := periodic(float64(x)/8, float64(y)/21.33, seed, 8, 3)
			if still {
				a = 0.5 + 0.45*(periodic(float64(x)/8, float64(y)/8, seed, 8, 8)-0.5)
			}
			b := periodic(float64(x)/(S/16.0), float64(y)/(S/8.0), seed+1, 16, 8)
			c := shade(ramp, 0.15+0.6*a+0.25*(b-0.5), x, y)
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

type sprite struct {
	img    *image.NRGBA
	ox, oy int
	w, h   int
}

func (s sprite) set(x, y int, c color.RGBA) {
	if x < 0 || y < 0 || x >= s.w || y >= s.h {
		return
	}
	s.img.SetNRGBA(s.ox+x, s.oy+y, color.NRGBA{c.R, c.G, c.B, 255})
}

func (s sprite) filled(x, y int) bool {
	if x < 0 || y < 0 || x >= s.w || y >= s.h {
		return false
	}
	return s.img.NRGBAAt(s.ox+x, s.oy+y).A > 0
}

type blob struct{ x, y, r float64 }

var (
	rampOak   = hexes("#183a22", "#1f4a28", "#285c2f", "#336f36", "#43843f", "#5a9b4b", "#78b45c")
	rampFir   = hexes("#0c2a20", "#123628", "#18442f", "#1f5338", "#296443", "#36764f", "#4b8b5e")
	rampBark  = hexes("#2e1d10", "#43291a", "#563622", "#6b462b", "#835a37", "#9a7046")
	rampGiant = hexes("#16341f", "#1c4226", "#24522c", "#2d6332", "#3a763a", "#4f8c45", "#6aa553", "#8cc268")
)

// trunk draws a trunk from (cx, top) to the foot at (cx, foot), w wide,
// flaring into roots at the foot; lit from the left.
func trunk(s sprite, cx, top, foot int, w, flare float64, seed int) {
	for y := top; y <= foot; y++ {
		t := float64(y-top) / float64(max(1, foot-top))
		half := w/2 + flare*math.Pow(t, 4)
		for x := int(math.Floor(float64(cx) - half)); x <= int(math.Ceil(float64(cx)+half)); x++ {
			u := (float64(x) + 0.5 - float64(cx)) / half // -1 left .. 1 right
			if math.Abs(u) > 1 {
				continue
			}
			v := 0.68 - 0.5*u - 0.25*u*u
			v += 0.25 * (vnoise(float64(x)/1.5, float64(y)/6, seed, 0) - 0.5) // bark grooves
			if y-top < 3 {
				v -= 0.3 // in the canopy's shade
			}
			s.set(x, y, shade(rampBark, v, x, y))
		}
	}
}

// canopy fills overlapping leaf clumps, each lit from the upper left, darker
// where a clump tucks under another, edged dark at the bottom right.
func canopy(s sprite, blobs []blob, ramp []color.RGBA, seed int) {
	lx, ly := -0.55, -0.83
	owner := make([]int, s.w*s.h)
	for i := range owner {
		owner[i] = -1
	}
	for y := 0; y < s.h; y++ {
		for x := 0; x < s.w; x++ {
			fx, fy := float64(x)+0.5, float64(y)+0.5
			for i, b := range blobs {
				// Leafy edges: the rim bulges in little clumps.
				rr := b.r + 2.6*(vnoise(fx/2.6, fy/2.6, seed+3+i, 0)-0.5)*2
				if math.Hypot(fx-b.x, fy-b.y) <= rr {
					owner[y*s.w+x] = i // later clumps sit in front
				}
			}
		}
	}
	in := func(x, y int) bool {
		return x >= 0 && y >= 0 && x < s.w && y < s.h && owner[y*s.w+x] >= 0
	}
	for y := 0; y < s.h; y++ {
		for x := 0; x < s.w; x++ {
			i := owner[y*s.w+x]
			if i < 0 {
				continue
			}
			b := blobs[i]
			nx, ny := (float64(x)+0.5-b.x)/b.r, (float64(y)+0.5-b.y)/b.r
			l := -(nx*lx + ny*ly) // -1 .. 1, toward the light
			v := 0.5 + 0.38*l
			// The whole crown is lit from the top too.
			v += 0.18 * (0.5 - float64(y)/float64(s.h))
			// Leaves: small clumps, each lit on its own, creased between.
			d1, d2, cx, cy := worley(float64(x)+0.5, float64(y)+0.5, 5.5, seed)
			ln := -((float64(x)+0.5-cx)/4*lx + (float64(y)+0.5-cy)/4*ly)
			v += 0.2*max(-1, min(1, ln)) + 0.08*(hashF(x, y, seed)-0.5)
			if d2-d1 < 0.9 && ln < 0.3 {
				v -= 0.16
			}
			// Tucked under a clump that sits in front: in its shadow.
			if in(x, y-2) && owner[(y-2)*s.w+x] != i && owner[(y-2)*s.w+x] > i {
				v -= 0.25
			}
			for k := 1; k <= 3; k++ { // under a clump in front of it
				if in(x, y-k) && owner[(y-k)*s.w+x] > i {
					v -= 0.12
				}
			}
			c := shade(ramp, v, x, y)
			if !in(x+1, y+1) || !in(x, y+1) {
				c = ramp[0]
			} else if !in(x-1, y-1) || !in(x, y-1) {
				c = ramp[max(0, min(len(ramp)-1, int(v*float64(len(ramp)))+1))]
			}
			s.set(x, y, c)
		}
	}
}

// fir draws tiers of drooping boughs, the lowest first, each upper tier
// hanging over the one below.
func fir(s sprite, cx float64, top, foot int, half float64, tiers, seed int) {
	span := float64(foot - top)
	for t := tiers - 1; t >= 0; t-- {
		t0 := float64(top) + span*float64(t)/float64(tiers+1)*1.05
		t1 := float64(top) + span*float64(t+2)/float64(tiers+1)
		w := half * (0.35 + 0.65*float64(t+1)/float64(tiers))
		for y := int(t0); y <= int(t1)+3; y++ {
			for x := int(cx - w - 1); x <= int(cx+w+1); x++ {
				fx, fy := float64(x)+0.5, float64(y)+0.5
				u := (fx - cx) / w
				if math.Abs(u) > 1 {
					continue
				}
				// The skirt's lower edge droops at the sides, ragged.
				edge := t1 - 2.5*math.Abs(u) + 2*math.Abs(u)*u*0 + 2.2*(vnoise(fx/2, float64(t), seed, 0)-0.5)
				reach := (fy - t0) / (t1 - t0) // how far down the tier
				if fy > edge+2 || math.Abs(u) > reach*1.15+0.05 {
					continue
				}
				v := 0.55 - 0.42*u // lit from the left
				v += 0.35 * (reach - 0.55)
				v += 0.2 * (vnoise(fx/1.5, fy/1.5, seed+5, 0) - 0.5)
				if fy > edge {
					v = 0.95 // needle tips catching the light
					if u > 0.3 {
						v = 0.45
					}
				}
				s.set(x, y, shade(rampFir, v, x, y))
			}
		}
	}
}

func drawTrees() image.Image {
	frames := 7
	img := image.NewNRGBA(image.Rect(0, 0, treeW*frames, treeH))
	fr := func(i int) sprite { return sprite{img, i * treeW, 0, treeW, treeH} }

	// Grown oaks: a stout trunk and a broad crown of clumps.
	oaks := [][]blob{
		{{14, 27, 10}, {34, 26, 10}, {24, 17, 12}, {17, 36, 9}, {32, 36, 9.5}, {24, 30, 11}, {22, 12, 7}},
		{{15, 24, 11}, {33, 22, 10}, {25, 14, 10}, {16, 35, 9}, {33, 34, 10}, {25, 28, 11.5}},
		{{24, 15, 11}, {13, 30, 9}, {35, 30, 9}, {19, 24, 10}, {30, 21, 10}, {24, 34, 11}},
	}
	for i, bl := range oaks {
		s := fr(i)
		trunk(s, treeFootX, 34, treeFootY, 7, 3.5, 30+i)
		canopy(s, bl, rampOak, 40+i)
	}
	// A young oak: a slim trunk, a smaller crown.
	s := fr(3)
	trunk(s, treeFootX, 38, treeFootY, 4, 2, 33)
	canopy(s, []blob{{18, 33, 7}, {30, 32, 7}, {24, 26, 8}, {24, 37, 7.5}}, rampOak, 43)
	// Grown firs, and a young one.
	for i := 0; i < 2; i++ {
		s := fr(4 + i)
		trunk(s, treeFootX, 50, treeFootY, 5, 2, 50+i)
		fir(s, 24+float64(i), 2+i*2, 54, 19-float64(i)*1.5, 5, 60+i)
	}
	s = fr(6)
	trunk(s, treeFootX, 52, treeFootY, 3, 1.5, 52)
	fir(s, 24, 24, 56, 11, 4, 62)
	return img
}

// drawGiantTree draws the giant tree: a vast crown over a hollow trunk with
// buttress roots.
func drawGiantTree() image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, giantImgW, giantImgH))
	s := sprite{img, 0, 0, giantImgW, giantImgH}
	cx := giantFootX
	// Buttress roots, splayed along the ground, lit from the top left.
	for _, r := range [][4]float64{{-16, -58, 10, 9}, {16, 60, 12, 9}, {-8, -30, 14, 7}, {9, 34, 15, 7}, {0, 4, 12, 6}} {
		x0, x1, drop, w0 := r[0], r[1], r[2], r[3]
		for k := 0.0; k <= 1; k += 0.01 {
			x := float64(cx) + x0 + (x1-x0)*k
			y := float64(giantFootY) - 12 + drop*math.Sqrt(k)
			ww := w0 * (1 - 0.8*k)
			for yy := y - ww; yy <= y+ww*0.4; yy++ {
				v := 0.8 - 0.9*(yy-(y-ww))/(ww*1.4)
				v += 0.2 * (vnoise(x/2, yy/2, 71, 0) - 0.5)
				s.set(int(x), int(yy), shade(rampBark, v, int(x), int(yy)))
			}
		}
	}
	trunk(s, cx, 70, giantFootY-8, 36, 14, 72)
	// The hollow: a dark mouth with a warm glow from a lantern inside.
	for y := giantFootY - 34; y <= giantFootY-8; y++ {
		for x := cx - 12; x <= cx+12; x++ {
			fx, fy := float64(x)+0.5-float64(cx), float64(y)+0.5-float64(giantFootY-14)
			if fx*fx/144+fy*fy/400 <= 1 && fy < 6 {
				c := hex("#1a110a")
				if d := math.Hypot(fx+3, fy+4); d < 5 {
					c = mix(hex("#f0c060"), hex("#7a4a1a"), d/5)
				} else if fx*fx/144+fy*fy/400 > 0.75 {
					c = hex("#2e1d10")
				}
				s.set(x, y, c)
			}
		}
	}
	// Moss on the roots' tops, ivy up the trunk.
	for i := 0; i < 160; i++ {
		x, y := int(hashU(i, 0, 73)%giantImgW), giantFootY-int(hashU(i, 1, 73)%120)
		if s.filled(x, y) && !s.filled(x, y-1) || (i%3 == 0 && s.filled(x, y) && hashF(x, y, 74) < 0.3 && x < cx-6) {
			s.set(x, y, rampGiant[4+int(hashU(i, 2, 73)%3)])
		}
	}
	// The crown: a dome of huge clumps.
	var bl []blob
	for _, b := range [][3]float64{
		{60, 64, 30}, {148, 62, 30}, {104, 36, 34}, {74, 34, 24}, {136, 34, 24},
		{34, 88, 22}, {174, 88, 22}, {104, 14, 20},
		{70, 92, 26}, {138, 92, 26}, {104, 70, 34}, {104, 104, 22},
	} {
		bl = append(bl, blob{b[0], b[1], b[2]})
	}
	canopy(s, bl, rampGiant, 75)
	// Lichen-pale glints and a few fireflies in the leaves.
	for i := 0; i < 26; i++ {
		x, y := int(hashU(i, 0, 76)%giantImgW), int(hashU(i, 1, 76)%120)
		if s.filled(x, y) && y < 115 {
			s.set(x, y, hex("#d8f0a0"))
		}
	}
	return img
}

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
