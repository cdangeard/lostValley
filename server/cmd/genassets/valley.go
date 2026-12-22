package main

import (
	"math"
	"math/rand"
)

// The shape of the valley, 128 × 112. Its places come from its own legends,
// and each can be told from afar by its outline:
//
//   - the farm, north-west, is the first valley's west bank, kept as it was;
//   - the Grand Orme, the giant hollow elm of Orme-Creux, lies across the
//     valley: its trunk is a covered way, a bridge over the river, and a wall
//     between north and south, open only at its breaches;
//   - the city of Orme-Creux, east, is built in rings around the elm's stump;
//   - the Spirale des Fées, north-east, a mossy path coiled in the deep wood;
//   - the Lac du Croissant, north, a crescent moon of water;
//   - the Dragon Endormi, south-east, hills that sleep curled around a hoard;
//   - the Étang des Saules, west, and its islands linked by pontoons;
//   - the Verger Oublié, south of the farm, planted in rows by the elves;
//   - the Bois des Brumes, south-west, with its glade and the Lac Gris.
//
// Roads wind and close into loops: no place is a dead end but the spiral's
// heart, and every landmark has at least two ways in.
const (
	valleyW = 128
	valleyH = 112

	// West of this column (and north of row mapH) the first valley is kept
	// tile for tile, resources and their IDs included.
	keptW = 27
	// Saved resources are found by ID: new nodes start past every ID used by
	// earlier maps, so that an old save never touches them.
	firstNewID = 3000
)

type pt struct{ x, y float64 }

var (
	cityC    = pt{94.5, 60.5} // the stump, the city's centre
	crownEnd = pt{35, 36.5}   // where the fallen trunk ends
	spiralC  = pt{110.5, 18.5}
	moonC    = pt{66, 16}
	dragonC  = pt{105, 93}
	pondC    = pt{30, 58}
	greyC    = pt{16, 97}
	gladeC   = pt{56.5, 95.5}
)

const (
	stumpR   = 5.4  // the stump's outer radius
	trunkOff = 17.5 // the trunk starts this far from the stump's centre
	cityR    = 15.5
)

var steles = []stele{
	{94, 60, "Souche du Grand Orme. Mille anneaux, mille étés. Au dernier, l'arbre est tombé, et la vallée s'est refermée."},
	{61, 45, "Le Grand Orme. Passe par son cœur : son tronc enjambe la rivière et mène, tout droit, à la cité qu'il abritait."},
	{110, 18, "Cœur de la Spirale. Les fées marchent en rond pour ne jamais arriver. Toi, tu es arrivé. Ne cueille pas tout."},
	{69, 13, "Lac du Croissant. La lune s'y est baignée une nuit, dit-on, et y a laissé sa forme."},
	{105, 93, "Le Dragon Endormi. Ces collines respirent. Mine doucement."},
	{32, 59, "Étang des Saules. Les roseaux gardent les berges ; coupe-les, ils repoussent à la saison suivante."},
	{17, 43, "Verger Oublié. Les elfes plantaient en rangs, un arbre pour chaque naissance."},
	{18, 73, "Bois des Brumes. La brume garde ce qu'elle cache ; ce que tu as vu, tu le gardes."},
	{56, 95, "Cœur des Brumes. Les elfes d'Orme-Creux venaient ici écouter la forêt respirer. La brume ne s'y pose jamais."},
	{16, 97, "Lac Gris. Par temps clair, on dit qu'on voit le fond. Personne ne se souvient d'un temps clair."},
}

// places are named areas: the client greets the player who enters one.
var places = []struct {
	name       string
	x, y, w, h int
}{
	{"Le Grand Orme", 36, 34, 41, 21},
	{"Orme-Creux, la cité des anneaux", 78, 44, 34, 34},
	{"La Spirale des Fées", 96, 4, 29, 29},
	{"Le Lac du Croissant", 56, 6, 21, 21},
	{"Le Dragon Endormi", 87, 80, 37, 28},
	{"L'Étang des Saules", 14, 48, 34, 21},
	{"Le Verger Oublié", 4, 34, 21, 14},
	{"Le Cœur des Brumes", 49, 90, 16, 12},
	{"Le Lac Gris", 6, 89, 21, 16},
	{"Le Bois des Brumes", 1, 77, 80, 34},
}

// ---------- geometry ----------

func inOrchard(x, y int) bool { return x >= 4 && x < 25 && y >= 35 && y < 48 }

func dist(a, b pt) float64 { return math.Hypot(a.x-b.x, a.y-b.y) }

func ellipse(p, c pt, rx, ry float64) float64 {
	return math.Hypot((p.x-c.x)/rx, (p.y-c.y)/ry)
}

// curve samples a smooth line through pts (Catmull-Rom), a point every
// quarter of a tile or less.
func curve(pts ...pt) []pt {
	at := func(i int) pt { return pts[max(0, min(len(pts)-1, i))] }
	var out []pt
	for i := 0; i+1 < len(pts); i++ {
		a, b, c, d := at(i-1), at(i), at(i+1), at(i+2)
		n := int(dist(b, c)*6) + 1
		for k := 0; k < n; k++ {
			t := float64(k) / float64(n)
			f := func(a, b, c, d float64) float64 {
				return 0.5 * (2*b + (c-a)*t + (2*a-5*b+4*c-d)*t*t + (3*b-a-3*c+d)*t*t*t)
			}
			out = append(out, pt{f(a.x, b.x, c.x, d.x), f(a.y, b.y, c.y, d.y)})
		}
	}
	return append(out, pts[len(pts)-1])
}

// trunkAt gives p's place in the fallen trunk: how far along it from the
// stump's centre, how far from its axis (signed), and its half-width there.
func trunkAt(p pt) (along, across, half float64) {
	l := dist(cityC, crownEnd)
	ux, uy := (crownEnd.x-cityC.x)/l, (crownEnd.y-cityC.y)/l
	dx, dy := p.x-cityC.x, p.y-cityC.y
	along, across = dx*ux+dy*uy, dx*uy-dy*ux
	k := (along - trunkOff) / (l - trunkOff)
	half = 4.6 - 1.5*k + 0.25*math.Sin(along*0.7)
	return
}

// dragonAt says whether p is on the sleeping dragon's body: a long curled
// ridge, thick at the shoulders, thin at the tail, its head laid by its tail.
func dragonAt(p pt) bool {
	const a0, sweep = -0.32 * math.Pi, 1.56 * math.Pi // from the neck, clockwise
	dx, dy := (p.x-dragonC.x)/13.5, (p.y-dragonC.y)/9.5
	a := math.Mod(math.Atan2(dy, dx)-a0+4*math.Pi, 2*math.Pi)
	if a <= sweep {
		k := a / sweep
		thick := 0.07 + 0.2*math.Pow(1-k, 0.8)
		if k < 0.12 {
			thick = 0.17 + k*0.6 // the neck
		}
		d := math.Hypot(dx, dy) - 1
		// A crest of spikes along the back.
		if spike := math.Mod(a*13.5, 3.4); spike < 1.2 && k < 0.8 {
			thick += 0.09
			if d > 0 {
				return d < thick
			}
			thick -= 0.09
		}
		return math.Abs(d) < thick
	}
	return false
}

// lay is smooth noise over the tiles, in blobs of about size tiles, spread
// over most of [0, 1].
type lay struct {
	size float64
	seed int
}

func (l lay) at(x, y int) float64 {
	v := fbm(float64(x)+7.3, float64(y)+3.7, l.size, l.seed, 3)
	return max(0, min(0.999, (v-0.5)*1.7+0.5))
}

// ---------- map ----------

func shapeValley(first tiledMap) tiledMap {
	r := rand.New(rand.NewSource(808))
	nBase, nDetail, nEdge := lay{18, 51}, lay{7, 52}, lay{14, 53}
	ground := make([]int, valleyW*valleyH)
	in := func(x, y int) bool { return x >= 0 && y >= 0 && x < valleyW && y < valleyH }
	kept := func(x, y int) bool { return x < keptW && y < mapH }
	get := func(x, y int) int { return ground[y*valleyW+x] - 1 }
	set := func(x, y, t int) {
		if in(x, y) && !kept(x, y) {
			ground[y*valleyW+x] = t + 1
		}
	}
	each := func(f func(x, y int, p pt)) {
		for y := 0; y < valleyH; y++ {
			for x := 0; x < valleyW; x++ {
				if !kept(x, y) {
					f(x, y, pt{float64(x) + 0.5, float64(y) + 0.5})
				}
			}
		}
	}
	old := first.Layers[0].Data
	for y := 0; y < mapH; y++ {
		for x := 0; x < keptW; x++ {
			t := old[y*mapW+x]
			if x > 23 && y > 6 && (t == tSand+1 || t == tWater+1) {
				t = tGrass + 1 // the river has moved east
			}
			ground[y*valleyW+x] = t
		}
	}

	// Broad lands.
	mist := make([]bool, valleyW*valleyH)
	each(func(x, y int, p pt) {
		nb, nd := nBase.at(x, y), nDetail.at(x, y)
		t := tGrass
		switch f := r.Float64(); {
		case f < 0.07:
			t = tGrassFlowers
		case f < 0.12 && y > 30:
			t = tGrassBlue
		}
		edge := min(p.x, float64(valleyW)-p.x, float64(valleyH)-p.y, p.y-2)
		if edge < 3+3*nd {
			t = tForestFloor
		}
		// Woods along the elm's south side and between the lakes and the city.
		if nb > 0.66-0.1*smooth(max(0, min(1, (p.y-18)/24))) {
			t = tForestFloor
		}
		if inOrchard(x, y) {
			t = tGrass
		}
		// The deep wood of the north-east.
		if e := ellipse(p, pt{112, 14}, 26, 25) + (nb-0.5)*0.35; e < 1.12 {
			t = tForestFloor
			if e < 1 {
				t = tDeepForest
			}
		}
		// The dragon's hills.
		if e := ellipse(p, pt{106, 94}, 25, 19) + (nb-0.5)*0.35; e < 1 {
			t = tHill
		}
		// The Bois des Brumes.
		if south := p.y - 74 - 7*nEdge.at(x, 5) - max(0, p.x-66)*0.9; south > 0 && t != tHill {
			t = tForestFloor
			if south > 3 {
				t = tMistForest
				mist[y*valleyW+x] = true
			}
		}
		// Marsh around the pond.
		if e := ellipse(p, pondC, 14.5, 9) + (nb-0.5)*0.3; e < 1.32 {
			t = tMarsh
		}
		set(x, y, t)
	})

	// Still water: the pond with its islands, the crescent, the Lac Gris.
	islands := []struct {
		c pt
		r float64
	}{{pt{22.5, 56}, 2.5}, {pt{32, 59.5}, 3.3}, {pt{40, 55}, 2.3}, {pt{29, 52.5}, 1.3}, {pt{26, 63}, 1.5}, {greyC, 2.3}}
	each(func(x, y int, p pt) {
		nd := (nDetail.at(x, y) - 0.5)
		water := ellipse(p, pondC, 14.5, 9)+nd*0.3 < 1 ||
			ellipse(p, greyC, 8.5, 6)+nd*0.3 < 1 ||
			(dist(p, moonC) < 8.6 && dist(p, pt{69.6, 12.8}) > 6.6)
		if !water {
			if dist(p, pt{69.6, 12.8}) < 5.6 {
				set(x, y, tMoss) // the moon's dark side, a clear lawn
			}
			return
		}
		mist[y*valleyW+x] = mist[y*valleyW+x] && true
		for _, i := range islands {
			if dist(p, i.c)+nd < i.r {
				set(x, y, tMoss)
				return
			}
		}
		set(x, y, tWater)
	})

	// The river: from the northern wood it bends around the farm, passes under
	// the fallen elm, feeds the pond, and wanders off through the mist. Twice
	// it splits around an island.
	flow := curve(pt{32, -1}, pt{31.5, 6}, pt{35, 12}, pt{33.5, 18}, pt{37, 24}, pt{43, 30}, pt{44.5, 37}, pt{40, 44},
		pt{34, 49}, pt{31, 58}, pt{36, 67}, pt{43, 73}, pt{41, 81}, pt{34, 88}, pt{33, 95}, pt{39, 102}, pt{42, 108}, pt{42, 113})
	arms := [][]pt{
		curve(pt{35.5, 22}, pt{34, 28}, pt{38, 34}, pt{43.5, 37}),
		curve(pt{43, 73}, pt{50, 79}, pt{49.5, 86}, pt{41, 93}, pt{34.5, 97}),
	}
	stamp := func(line []pt, rad func(pt) float64, f func(x, y int)) {
		for _, p := range line {
			q := rad(p)
			for y := int(p.y - q); y <= int(p.y+q); y++ {
				for x := int(p.x - q); x <= int(p.x+q); x++ {
					if in(x, y) && !kept(x, y) && math.Hypot(float64(x)+0.5-p.x, float64(y)+0.5-p.y) <= q {
						f(x, y)
					}
				}
			}
		}
	}
	wet := func(x, y int) {
		if ellipse(pt{float64(x), float64(y)}, pondC, 14, 8.5) < 0.95 {
			return // through the pond the current is lost
		}
		set(x, y, tWater)
		riverTiles[[2]int{x, y}] = true
	}
	stamp(flow, func(p pt) float64 { return 2.3 + 0.5*math.Sin(p.y*0.35) }, wet)
	for _, a := range arms {
		stamp(a, func(pt) float64 { return 1.3 }, wet)
	}
	// Banks: sand here, reeds and grass there.
	each(func(x, y int, p pt) {
		if t := get(x, y); t == tWater || t == tMarsh || t == tMoss {
			return
		}
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				if in(x+dx, y+dy) && get(x+dx, y+dy) == tWater {
					if nDetail.at(x, y) > 0.72 && y > 24 {
						set(x, y, tMarsh)
					} else {
						set(x, y, tSand)
					}
				}
			}
		}
	})

	// The Dragon Endormi: a ridge of rock, a head with its horns, an eye.
	head := pt{107, 82}
	each(func(x, y int, p pt) {
		if dragonAt(p) || ellipse(p, head, 4.6, 2.7) < 1 || ellipse(p, pt{102.2, 83.2}, 2.6, 1.6) < 1 {
			set(x, y, tCliff)
		} else if ellipse(p, dragonC, 9.5, 6.2) < 1 {
			set(x, y, tHill)
		}
	})
	stamp(curve(pt{110, 81}, pt{114, 79}, pt{118, 79}), func(pt) float64 { return 0.75 }, func(x, y int) { set(x, y, tCliff) })
	stamp(curve(pt{108.5, 80}, pt{110.5, 77}, pt{114, 75.5}), func(pt) float64 { return 0.75 }, func(x, y int) { set(x, y, tCliff) })
	stamp(curve(pt{108, 82.5}, pt{112, 84.5}, pt{115.5, 88.5}), func(pt) float64 { return 2.3 }, func(x, y int) { set(x, y, tCliff) })
	set(105, 81, tMoss)

	// Roads. They wind, and lead on: every one is part of a loop.
	paths := map[[2]int]bool{}
	pave := func(x, y int) {
		if x < 1 || y < 1 || x >= valleyW-1 || y >= valleyH-1 {
			return
		}
		switch get(x, y) {
		case tWater, tBridge:
			set(x, y, tBridge)
		case tMoss:
		case tCliff:
			return
		default:
			set(x, y, tPath)
		}
		paths[[2]int{x, y}] = true
	}
	road := func(rad float64, pts ...pt) { stamp(curve(pts...), func(pt) float64 { return rad }, pave) }
	const wide, track = 1.25, 0.85
	// From the farm's old road, over the bridge, to the crossroads.
	road(wide, pt{26, 18}, pt{38, 18}, pt{46, 21}, pt{52, 26}, pt{60, 30})
	// North-east: past the crescent to the fairies' wood.
	road(wide, pt{60, 30}, pt{70, 29}, pt{78, 24}, pt{86, 19}, pt{96, 19})
	road(track, pt{78, 24}, pt{79, 16}, pt{75, 10}, pt{71, 12})
	// Around the city by the east.
	road(track, pt{92, 19.5}, pt{95, 29}, pt{106, 36}, pt{116, 44}, pt{117, 55}, pt{111, 60.5})
	// Straight on to the city's north gate, and south through the elm.
	road(wide, pt{70, 29}, pt{80, 33}, pt{90, 37}, pt{94.5, 45})
	road(wide, pt{60, 30}, pt{61, 38}, pt{63.5, 48}, pt{61, 56}, pt{63, 65}, pt{74, 71}, pt{86, 78}, pt{94.5, 76})
	// From the elm to the pond's east bank, then island to island.
	road(track, pt{61, 56}, pt{54, 54}, pt{46, 54})
	road(track, pt{46, 54}, pt{40, 55}, pt{32, 60}, pt{22.5, 56}, pt{13, 56})
	// From the farm south: through the orchard, to the pond's west bank.
	road(track, pt{20, 31}, pt{19, 37}, pt{14, 44}, pt{10, 50}, pt{13, 56}, pt{11, 65}, pt{14, 73})
	// To the elm's crown, along the west bank.
	road(track, pt{19, 36}, pt{26, 35}, pt{34, 37})
	// Into the mist: by the Lac Gris, or straight to the glade.
	road(track, pt{15, 73}, pt{17, 82}, pt{25, 84.5}, pt{32, 84.5}, pt{43, 84.5}, pt{53, 84.5}, pt{57, 89}, pt{57, 93})
	road(track, pt{17, 82}, pt{6, 88}, pt{5, 98}, pt{12, 106}, pt{24, 105}, pt{28, 98}, pt{25, 84.5})
	road(track, pt{25, 97}, pt{16, 98})
	// Out of the glade: north to the city, east to the dragon.
	road(track, pt{58, 95}, pt{66, 88}, pt{70, 79}, pt{74, 71})
	road(track, pt{58, 96}, pt{68, 102}, pt{80, 101}, pt{86, 90}, pt{92, 80}, pt{94.5, 76})
	road(track, pt{92, 80}, pt{95.5, 83.5}, pt{98, 87.5}, pt{102, 92})
	road(track, pt{111, 60.5}, pt{120, 66}, pt{121, 74}, pt{122, 86}, pt{122, 98}, pt{114, 107}, pt{100, 107}, pt{86, 105}, pt{80, 101})

	// The Grand Orme across all that. Bark walls, hollow wood inside; the
	// road goes through its breach, and a smaller one opens near the crown.
	each(func(x, y int, p pt) {
		along, across, half := trunkAt(p)
		end := dist(cityC, crownEnd)
		ragged := (nDetail.at(x, y) - 0.5) * 3
		if along < trunkOff+ragged*0.4 || along > end+ragged || math.Abs(across) > half {
			return
		}
		breach := (math.Abs(along-33.5) < 2.2) || (math.Abs(along-46) < 1.5 && across > 0)
		wall := math.Abs(across) > half-1.35
		switch {
		case wall && breach:
			set(x, y, tPath)
			paths[[2]int{x, y}] = true
		case wall:
			set(x, y, tBark)
			delete(paths, [2]int{x, y})
		default:
			set(x, y, tHollow)
			if math.Abs(across) < 1 {
				paths[[2]int{x, y}] = true // a clear way through
			}
		}
		delete(riverTiles, [2]int{x, y})
	})
	// Its last boughs, bare, spread over the west bank.
	for _, b := range [][]pt{
		{{36, 34.5}, {33, 32}, {30.5, 29.5}}, {{35.5, 38.8}, {32, 40}, {30, 43.5}}, {{33, 32}, {30, 32.8}},
		{{52, 40.2}, {53, 36.5}, {51, 33.5}}, {{53, 37}, {55.5, 34.5}}, {{70, 56}, {68, 59.5}, {69.5, 62}},
	} {
		stamp(curve(b...), func(pt) float64 { return 0.8 }, func(x, y int) {
			if t := get(x, y); t != tHollow && t != tWater && !paths[[2]int{x, y}] {
				set(x, y, tBark)
			}
		})
	}

	// Orme-Creux: rings of ruins around the stump, cut by four avenues.
	each(func(x, y int, p pt) {
		d := dist(p, cityC)
		dx, dy := p.x-cityC.x, p.y-cityC.y
		if d > cityR+0.5 {
			return
		}
		along, across, _ := trunkAt(p)
		avenue := math.Abs(dx) < 1.6 || math.Abs(dy) < 1.6 || (along > 0 && math.Abs(across) < 2)
		crumbled := r.Float64()
		delete(paths, [2]int{x, y})
		switch {
		case d < stumpR-1.2:
			set(x, y, tHollow)
		case d < stumpR:
			if avenue && math.Abs(dx) < 1.6 {
				set(x, y, tHollow) // steps cut north and south
			} else {
				set(x, y, tBark)
			}
		case avenue:
			set(x, y, tRuinFloor)
			paths[[2]int{x, y}] = true
		case d < 8.3:
			set(x, y, tRuinFloor)
		case d < 9.4:
			set(x, y, tRuinFloor)
			if crumbled < 0.72 {
				set(x, y, tRuinWall)
			}
		case d < 12.4: // gardens gone wild
			t := tGrassFlowers
			if nDetail.at(x, y) > 0.5 {
				t = tGrassBlue
			}
			set(x, y, t)
		case d < 14.4:
			set(x, y, tRuinFloor)
			if crumbled < 0.12 {
				set(x, y, tGrass)
			}
		default:
			if crumbled < 0.66 {
				set(x, y, tRuinWall)
			}
		}
	})

	// The Spirale des Fées: two turns of moss through a wall of firs.
	spiral := map[[2]int]bool{}
	{
		var line []pt
		const turns, rOut, rIn = 2.0, 13.5, 2.5
		for i := 0; i <= 900; i++ {
			k := float64(i) / 900
			a := math.Pi - k*turns*2*math.Pi
			q := rOut + (rIn-rOut)*k
			line = append(line, pt{spiralC.x + q*math.Cos(a), spiralC.y + q*math.Sin(a)})
		}
		each(func(x, y int, p pt) {
			if dist(p, spiralC) < 15 {
				set(x, y, tDeepForest)
				delete(paths, [2]int{x, y})
			}
			if dist(p, spiralC) < 3.4 {
				set(x, y, tMoss)
			}
		})
		stamp(line, func(pt) float64 { return 1.05 }, func(x, y int) {
			set(x, y, tMoss)
			paths[[2]int{x, y}] = true
			spiral[[2]int{x, y}] = true
		})
	}

	// The Cœur des Brumes: a clear glade and its ring of standing stones.
	each(func(x, y int, p pt) {
		g := ellipse(p, gladeC, 7.5, 5.5) + (nDetail.at(x, y)-0.5)*0.3
		if g >= 1 {
			return
		}
		set(x, y, tMoss)
		mist[y*valleyW+x] = g > 0.86 && r.Float64() < 0.5
	})
	for i := 0; i < 8; i++ {
		a := float64(i)*math.Pi/4 + math.Pi/8
		x, y := int(gladeC.x+math.Cos(a)*5), int(gladeC.y+math.Sin(a)*3.6)
		if !paths[[2]int{x, y}] {
			set(x, y, tRuinWall)
		}
	}
	// A smaller ring on the crescent's lawn.
	for i := 0; i < 6; i++ {
		a := float64(i) * math.Pi / 3
		x, y := int(69.5+math.Cos(a)*3.4), int(13.5+math.Sin(a)*3.4)
		if !paths[[2]int{x, y}] {
			set(x, y, tRuinWall)
		}
	}

	// ---------- what grows ----------

	occupied := map[[2]int]bool{}
	for _, s := range steles {
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				occupied[[2]int{s.x + dx, s.y + dy}] = true
			}
		}
		if t := get(s.x, s.y); t != tHollow && t != tHill {
			set(s.x, s.y, tMoss)
		}
	}
	var objects []tiledObject
	for _, o := range first.Layers[1].Objects {
		x, y := int(o.X)/tile, int(o.Y)/tile
		if !kept(x, y) || (y == mapH-1 && x > 0) {
			continue // the first valley's southern border is open now
		}
		objects = append(objects, o)
		occupied[[2]int{x, y}] = true
	}
	nextID := firstNewID
	free := func(x, y int) bool {
		if !in(x, y) || kept(x, y) || occupied[[2]int{x, y}] || paths[[2]int{x, y}] {
			return false
		}
		switch get(x, y) {
		case tWater, tCliff, tRuinWall, tBridge, tPath, tRuinFloor, tSand, tBark:
			return false
		}
		return true
	}
	add := func(kind string, x, y int, young bool) {
		if !free(x, y) {
			return
		}
		// A tree hides what stands north of it: keep the roads in sight.
		if tall := kind == "arbre" || kind == "sapin"; tall && y < valleyH-1 &&
			(paths[[2]int{x, y - 1}] || (paths[[2]int{x, y - 2}] && hashF(x, y, 54) < 0.6)) {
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
	// The valley's edge is closed by trees.
	for y := 0; y < valleyH; y++ {
		for x := 0; x < valleyW; x++ {
			if x > 0 && y > 0 && x < valleyW-1 && y < valleyH-1 {
				continue
			}
			if get(x, y) == tSand {
				set(x, y, tForestFloor)
			}
			if t := get(x, y); t == tMistForest || t == tDeepForest || t == tHill {
				add("sapin", x, y, false)
			} else {
				add("arbre", x, y, false)
			}
		}
	}
	// The firs that hide the spiral's next turn.
	each(func(x, y int, p pt) {
		if d := dist(p, spiralC); d < 15 && d > 3.4 && !spiral[[2]int{x, y}] && r.Float64() < 0.6 {
			add("sapin", x, y, false)
		}
	})
	// The orchard's rows.
	for y := 36; y < 48; y += 3 {
		for x := 5; x < 25; x += 3 {
			if t := get(x, y); (t == tGrass || t == tGrassFlowers || t == tGrassBlue) && r.Float64() < 0.85 {
				if (x/3+y/3)%3 == 0 {
					add("buisson-baies", x, y, false)
				} else {
					add("arbre", x, y, false)
				}
			}
		}
	}
	// Mushrooms in the spiral's heart; lanterns around the glade.
	for i := 0; i < 12; i++ {
		a := float64(i) * math.Pi / 6
		add("champignon", int(spiralC.x+math.Cos(a)*3), int(spiralC.y+math.Sin(a)*3), false)
	}
	for i := 0; i < 14; i++ {
		a := float64(i) * math.Pi / 7
		add("lanterne-des-brumes", int(gladeC.x+math.Cos(a)*7), int(gladeC.y+math.Sin(a)*5), false)
	}
	// The dragon's hoard: the best stone lies between its paws.
	each(func(x, y int, p pt) {
		if ellipse(p, dragonC, 9.5, 6.2) < 1 && get(x, y) == tHill && r.Float64() < 0.3 {
			add("rocher", x, y, false)
		}
	})

	type growth struct {
		kind string
		p    float64
	}
	flora := map[int][]growth{
		tForestFloor:  {{"arbre", 0.28}, {"buisson-baies", 0.02}, {"champignon", 0.012}},
		tDeepForest:   {{"sapin", 0.32}, {"arbre", 0.06}, {"champignon", 0.03}},
		tMistForest:   {{"sapin", 0.17}, {"arbre", 0.1}, {"lanterne-des-brumes", 0.02}, {"champignon", 0.02}, {"buisson-baies", 0.006}},
		tMoss:         {{"champignon", 0.05}, {"lanterne-des-brumes", 0.02}},
		tHill:         {{"rocher", 0.055}, {"sapin", 0.05}},
		tGrass:        {{"arbre", 0.02}, {"fleur-des-pres", 0.02}, {"buisson-baies", 0.006}, {"herbes", 0.02}},
		tGrassFlowers: {{"fleur-des-pres", 0.08}, {"buisson-baies", 0.01}},
		tGrassBlue:    {{"fleur-des-pres", 0.08}, {"arbre", 0.02}},
		tMarsh:        {{"roseau", 0.24}, {"herbes", 0.05}},
		tHollow:       {{"champignon", 0.05}},
	}
	for y := 1; y < valleyH-1; y++ {
		for x := 1; x < valleyW-1; x++ {
			if !free(x, y) || inOrchard(x, y) {
				continue
			}
			p := pt{float64(x) + 0.5, float64(y) + 0.5}
			if ellipse(p, gladeC, 7.5, 5.5) < 0.8 || dist(p, spiralC) < 3.4 || dist(p, cityC) < stumpR {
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
	// Meadows are not even: tall grass, flowers and groves come in patches.
	meadow := func(x, y int) bool {
		if !free(x, y) || inOrchard(x, y) {
			return false
		}
		t := get(x, y)
		return t == tGrass || t == tGrassFlowers || t == tGrassBlue
	}
	patch := func(n, count, spread int, young float64, kinds ...string) {
		for i := 0; i < n; i++ {
			cx, cy := r.Intn(valleyW), r.Intn(valleyH)
			if !in(cx, cy) || !meadow(cx, cy) {
				continue
			}
			for j := 0; j < count; j++ {
				x, y := cx+r.Intn(2*spread+1)-spread, cy+r.Intn(2*spread+1)-spread
				if in(x, y) && meadow(x, y) {
					add(kinds[j%len(kinds)], x, y, r.Float64() < young)
				}
			}
		}
	}
	patch(60, 5, 1, 0, "herbes")
	patch(45, 7, 2, 0.3, "fleur-des-pres")
	patch(45, 8, 2, 0.3, "arbre", "arbre", "buisson-baies")

	// ---------- markers and layers ----------

	markers := append([]tiledObject{}, first.Layers[2].Objects...)
	line := tiledObject{ID: nextID, Name: "riviere", Type: "riviere", Visible: true}
	nextID++
	for i := 0; i < len(flow); i += 6 {
		p := flow[i]
		line.Polyline = append(line.Polyline, tiledPt{X: math.Round(p.x * tile), Y: math.Round(max(0, min(valleyH, p.y)) * tile)})
	}
	markers = append(markers, line)
	for _, s := range steles {
		markers = append(markers, tiledObject{ID: nextID, Name: "stele", Type: "stele",
			X: float64(s.x * tile), Y: float64(s.y * tile), Width: tile, Height: tile, Visible: true,
			Properties: []tiledProp{{Name: "texte", Type: "string", Value: s.text}}})
		nextID++
	}
	for _, l := range places {
		markers = append(markers, tiledObject{ID: nextID, Name: "lieu", Type: "lieu",
			X: float64(l.x * tile), Y: float64(l.y * tile), Width: float64(l.w * tile), Height: float64(l.h * tile), Visible: true,
			Properties: []tiledProp{{Name: "nom", Type: "string", Value: l.name}}})
		nextID++
	}
	fog := make([]int, valleyW*valleyH)
	for i, on := range mist {
		if on {
			fog[i] = tMistForest + 1
		}
	}

	m := first
	m.Width, m.Height = valleyW, valleyH
	m.NextObjectID, m.NextLayerID = nextID, 5
	m.Layers = []tiledLayer{
		{ID: 1, Name: "sol", Type: "tilelayer", Width: valleyW, Height: valleyH, Data: ground, Opacity: 1, Visible: true},
		{ID: 2, Name: "ressources", Type: "objectgroup", DrawOrder: "topdown", Objects: objects, Opacity: 1, Visible: true},
		{ID: 3, Name: "reperes", Type: "objectgroup", DrawOrder: "topdown", Objects: markers, Opacity: 1, Visible: true},
		{ID: 4, Name: "brume", Type: "tilelayer", Width: valleyW, Height: valleyH, Data: fog, Opacity: 1, Visible: false},
	}
	m.Tilesets = []tiledTileset{terrainTileset()}
	return m
}

// ---------- art ----------

func drawElmTerrain(c canvas) {
	r := rand.New(rand.NewSource(809))
	c.fill(tBark, hex("#4a3424"))
	c.speckle(tBark, r, 40, hex("#3a2819"), hex("#5e4630"), hex("#6b7a3f"))
	c.fill(tHollow, hex("#9a7448"))
	for y := 2; y < tile; y += 4 {
		c.rect(tHollow, 0, y, tile, 1, hex("#84613a"))
	}
}

var (
	rampElmBark = hexes("#251c28", "#3a2a30", "#523b36", "#6c4f3e", "#876748", "#a48357", "#c2a26c")
	rampElmWood = hexes("#4a3036", "#6a4638", "#8a6040", "#a87b4c", "#c4975c", "#dcb474", "#eccd92")
)

// elmPlace is a pixel's place in the Grand Orme: how far along the trunk (or
// around the stump), how far from its axis (or its heart), its half-width.
func elmPlace(px, py int) (along, across, half float64, stump bool) {
	p := pt{(float64(px) + 0.5) / tile, (float64(py) + 0.5) / tile}
	if d := dist(p, cityC); d < stumpR+2 {
		return math.Atan2(p.y-cityC.y, p.x-cityC.x) * d, d, stumpR, true
	}
	along, across, half = trunkAt(p)
	return along, across, half, false
}

// stumpEdge rounds the stump off against the square paving around it: the
// paving shows past its rim, and its bark fills the notches between tiles.
func stumpEdge(tileAt func(x, y int) int, own, px, py int) (int, bool) {
	const rim = stumpR + 0.2
	p := pt{(float64(px) + 0.5) / tile, (float64(py) + 0.5) / tile}
	d := dist(p, cityC)
	switch {
	case d > stumpR+2:
		return 0, false
	case own == tRuinFloor && d < rim:
		k := (d - 0.8) / d // the tile a little nearer the heart
		in := tileAt(int(cityC.x+(p.x-cityC.x)*k), int(cityC.y+(p.y-cityC.y)*k))
		return in, in == tBark
	case (own == tBark || own == tHollow) && d > rim:
		return tRuinFloor, true
	}
	return 0, false
}

// barkPixel draws the walls of the elm: a rounded top furrowed along the
// grain, and below it a face, bark outside and split wood inside.
func barkPixel(g *groundMap, look, px, py int) rgba {
	const face = 11
	along, across, half, stump := elmPlace(px, py)
	fx, fy := float64(px), float64(py)
	foot := g.run(px, py, 0, 1, face+1)
	top := g.run(px, py, 0, -1, 3)
	furrow := vnoise(across*6+100, along*0.7+100, 41, 0)
	if foot < face {
		if foot < 1 {
			return rampElmBark[0]
		}
		v := 0.5 - 0.035*float64(face-foot) + 0.35*(furrow-0.5)
		if g.at(px, py+foot+1) == tHollow {
			// The inside of the wall: pale wood, split along the grain.
			return band(rampElmWood, v)
		}
		// Moss climbs from the foot of the wall.
		if look != lookWinter && float64(foot) < 7*fbm(fx, 0, 9, 46, 2)-1.5 {
			return band(looks3[look].moss, 0.1+0.4*furrow)
		}
		return band(rampElmBark, v)
	}
	if top < 1 {
		return rampElmBark[1]
	}
	if look == lookWinter && fbm(fx, fy, 13, 47, 2) > 0.42 {
		return band(looks3[look].grass, 0.55+0.3*furrow)
	}
	if look != lookWinter && fbm(fx, fy, 16, 42, 2) > 0.6 {
		return band(looks3[look].moss, 0.12+0.6*furrow)
	}
	v := 0.42 + 0.7*(furrow-0.5)
	if furrow < 0.3 {
		v -= 0.12 // deep furrows
	}
	switch {
	case foot == face:
		v = 0.9 // the lip above the face
	case top < 3:
		v += 0.22
	case !stump && across < 0:
		v += 0.12 * math.Min(1, -across/half) // the north side faces the light
	}
	return band(rampElmBark, v)
}

// hollowPixel draws the wood underfoot: long grain in the trunk, growth
// rings on the stump.
func hollowPixel(px, py int, dark float64) rgba {
	along, across, half, stump := elmPlace(px, py)
	if stump {
		wobble := 0.5 * vnoise(along/2+50, across, 43, 0)
		n := across*2.2 + wobble
		v := 0.86 - 0.05*across - dark
		if ring := math.Mod(n, 1); ring < 0.26 {
			v -= 0.2
		}
		// Cracks run out from the heart.
		a := along / math.Max(across, 0.1) * 7 / (2 * math.Pi)
		if off := math.Abs(a-math.Round(a)) * across; off < 0.05 && across > 1.2 && hashF(int(math.Round(a)), 0, 48) < 0.6 {
			v -= 0.4
		}
		return band(rampElmWood, v)
	}
	grain := vnoise(across*5+100, along*0.45+100, 44, 0)
	depth := math.Abs(across) / half // darker by the walls
	v := 0.62 + 0.35*(grain-0.5) - 0.22*depth*depth - dark
	if line := vnoise(across*9+30, along*0.3+60, 49, 0); line < 0.2 {
		v -= 0.16
	}
	return band(rampElmWood, v)
}
