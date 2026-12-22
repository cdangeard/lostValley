package world

import (
	"fmt"
	"slices"
)

// NatureDef is one wild species: trees, rocks, grasses, bushes, mushrooms…
// It lives in contenu.json under "nature". Every duration is in game hours,
// so the valley grows back at the offline pace too.
//
// A node goes through young stages (0 … len(Stages)-1) before it is mature
// (stage len(Stages)). Only a mature node gives its full yield. Struck or
// picked, it is depleted: a stump, rubble, cut grass or a bare bush, until
// Regrow hours later it grows back to RegrowStage.
type NatureDef struct {
	Name        string    `json:"nom"`
	Tool        string    `json:"outil"` // strikes it for its yield; "" = picked by hand (E)
	Hits        int       `json:"coups"`
	Item        string    `json:"objet"`
	Amount      int       `json:"quantite"`
	Stump       bool      `json:"souche,omitempty"`    // depleted, it stays solid; the pickaxe digs it out
	Vanishes    bool      `json:"disparait,omitempty"` // picked, it is gone for good
	Stages      []float64 `json:"stades"`              // hours spent in each young stage
	BlocksFrom  int       `json:"bloqueDes"`           // first stage that stops movement
	Regrow      float64   `json:"repousse"`            // hours a depleted node waits to grow back
	RegrowStage int       `json:"repousseStade"`       // the stage it grows back to
	Clear       string    `json:"arracher,omitempty"`  // a tool that pulls the whole plant out
	Biomes      []string  `json:"biomes"`              // ground it seeds itself on (tile property "biome")
	Spread      float64   `json:"propagation"`         // chance each morning that a mature node seeds a neighbour
	Radius      int       `json:"rayon"`               // how far it seeds
	Crowd       int       `json:"voisinsMax"`          // no seeding where more nodes than this stand around
	Wild        float64   `json:"apparition"`          // seedlings appearing at random each morning
	Cap         int       `json:"plafond"`             // never more of this species in the valley
}

// Mature is the stage of a grown node.
func (n *NatureDef) Mature() int { return len(n.Stages) }

// Picked reports whether the species is gathered by hand rather than struck.
func (n *NatureDef) Picked() bool { return n.Tool == "" }

func (n *NatureDef) check(id string, c *Content) error {
	if n.Name == "" {
		return fmt.Errorf("nature %q: needs a nom", id)
	}
	if n.Tool != "" {
		if _, ok := c.Tools[n.Tool]; !ok {
			return fmt.Errorf("nature %q: unknown tool %q", id, n.Tool)
		}
	}
	if n.Clear != "" {
		if _, ok := c.Tools[n.Clear]; !ok {
			return fmt.Errorf("nature %q: unknown clearing tool %q", id, n.Clear)
		}
	}
	if n.Item != "" && c.Items[n.Item] == "" {
		return fmt.Errorf("nature %q: item %q needs a name in objets", id, n.Item)
	}
	if n.Hits <= 0 {
		n.Hits = 1
	}
	if n.RegrowStage < 0 || n.RegrowStage > n.Mature() {
		return fmt.Errorf("nature %q: repousseStade out of range", id)
	}
	if n.BlocksFrom < 0 {
		return fmt.Errorf("nature %q: bloqueDes must be >= 0", id)
	}
	for _, h := range n.Stages {
		if h <= 0 {
			return fmt.Errorf("nature %q: stage hours must be positive", id)
		}
	}
	if n.Regrow <= 0 && !n.Vanishes {
		return fmt.Errorf("nature %q: repousse must be positive", id)
	}
	return nil
}

// FirstWildID is the first ID of nodes the valley grew by itself; lower IDs
// are the objects of the Tiled map.
const FirstWildID = 1_000_000

// ResourceNode is one live resource in a domain.
type ResourceNode struct {
	ID       int
	Kind     string
	At       Point
	Hits     int
	Stage    int
	Depleted bool
	Removed  bool    // gone for good: uprooted, picked, pulled out
	GrowAt   float64 // game minute of the next change (0: none)
	start    int     // the stage it had when the domain was made
	def      *NatureDef
}

// Wild reports whether the node grew by itself rather than came with the map.
func (r *ResourceNode) Wild() bool { return r.ID >= FirstWildID }

// Mature reports whether the node is fully grown and standing.
func (r *ResourceNode) Mature() bool {
	return !r.Removed && !r.Depleted && r.Stage >= r.def.Mature()
}

// blocks reports whether the node stops movement onto its tile.
func (r *ResourceNode) blocks() bool {
	if r.Depleted {
		return r.def.Stump
	}
	return r.Stage >= r.def.BlocksFrom
}

// blocksAt reports whether the node would block once at stage s.
func (r *ResourceNode) blocksAt(s int) bool { return s >= r.def.BlocksFrom }

// newNode builds a node of kind at stage, with its next change scheduled.
func (d *Domain) newNode(id int, kind string, at Point, stage int) *ResourceNode {
	def := d.content.Nature[kind]
	r := &ResourceNode{ID: id, Kind: kind, At: at, Stage: stage, start: stage, Hits: def.Hits, def: def}
	d.schedule(r, d.minutes)
	return r
}

// schedule sets when a node next changes, counting from the minute from.
func (d *Domain) schedule(r *ResourceNode, from float64) {
	switch {
	case r.Depleted && r.def.Regrow > 0:
		r.GrowAt = from + r.def.Regrow*60
	case !r.Depleted && r.Stage < r.def.Mature():
		r.GrowAt = from + r.def.Stages[r.Stage]*60
	default:
		r.GrowAt = 0
	}
}

func (d *Domain) addNode(r *ResourceNode) {
	d.resources = append(d.resources, r)
	d.resAt[r.At] = r
}

// removeNode takes a node off the map for good.
func (d *Domain) removeNode(r *ResourceNode) Event {
	r.Removed = true
	r.GrowAt = 0
	if d.resAt[r.At] == r {
		delete(d.resAt, r.At)
	}
	return Event{Msg: resourceMsg(r)}
}

// pruneWild forgets wild nodes that are gone: unlike map nodes, nothing needs
// to remember them.
func (d *Domain) pruneWild() {
	d.resources = slices.DeleteFunc(d.resources, func(r *ResourceNode) bool { return r.Removed && r.Wild() })
}

// growNature moves every node whose time has come to its next stage. Several
// stages may pass at once after a long absence.
func (d *Domain) growNature() []Event {
	var events []Event
	for _, r := range d.resources {
		if r.Removed || r.GrowAt <= 0 || d.minutes < r.GrowAt {
			continue
		}
		changed := false
		for r.GrowAt > 0 && d.minutes >= r.GrowAt {
			next := r.Stage + 1
			if r.Depleted {
				next = r.def.RegrowStage
			}
			// Nothing grows solid under someone's feet: it waits a little.
			if r.blocksAt(next) && !r.blocks() && d.standing(r.At) {
				r.GrowAt = d.minutes + 30
				break
			}
			at := r.GrowAt
			r.Depleted, r.Stage, r.Hits = false, next, r.def.Hits
			d.schedule(r, at)
			changed = true
		}
		if changed {
			events = append(events, Event{Msg: resourceMsg(r)})
		}
	}
	return events
}

// standing reports whether a player, creature or villager is on the tile.
func (d *Domain) standing(at Point) bool {
	return d.occupied(at) || d.creatureAt(at) != nil || d.villagerAt(at) != nil
}

// spreadNature runs each morning: mature plants seed their neighbourhood
// and a few seedlings come up at random on fitting ground. Never inside the
// domain, on paths, fields or next to buildings.
func (d *Domain) spreadNature() []Event {
	d.pruneWild()
	count := map[string]int{}
	for _, r := range d.resources {
		if !r.Removed {
			count[r.Kind]++
		}
	}
	var events []Event
	sow := func(kind string, at Point) {
		r := d.newNode(d.nextWildID, kind, at, 0)
		d.nextWildID++
		d.addNode(r)
		count[kind]++
		events = append(events, Event{Msg: resourceMsg(r)})
	}
	// Seeds fall next to their parent. Parents are those standing this
	// morning, not the seedlings they just made.
	parents := slices.Clone(d.resources)
	for _, r := range parents {
		def := r.def
		if !r.Mature() || def.Spread <= 0 || count[r.Kind] >= def.Cap || d.rng.Float64() >= def.Spread {
			continue
		}
		rad := max(1, def.Radius)
		for try := 0; try < 4; try++ {
			at := Point{r.At.X + d.rng.Intn(2*rad+1) - rad, r.At.Y + d.rng.Intn(2*rad+1) - rad}
			if at != r.At && d.wildSpot(def, at) {
				sow(r.Kind, at)
				break
			}
		}
	}
	// A few come from nowhere: the wind, the birds.
	for _, kind := range d.content.natureOrder {
		def := d.content.Nature[kind]
		n := int(def.Wild)
		if d.rng.Float64() < def.Wild-float64(n) {
			n++
		}
		for i := 0; i < n && count[kind] < def.Cap; i++ {
			tiles := d.biomeTiles(def.Biomes)
			if len(tiles) == 0 {
				break
			}
			for try := 0; try < 12; try++ {
				at := tiles[d.rng.Intn(len(tiles))]
				if d.wildSpot(def, at) {
					sow(kind, at)
					break
				}
			}
		}
	}
	return events
}

// biomeTiles lists the tiles of the map whose biome is one of biomes.
func (d *Domain) biomeTiles(biomes []string) []Point {
	var out []Point
	for _, b := range biomes {
		out = append(out, d.Map.BiomeTiles(b)...)
	}
	return out
}

// wildSpot reports whether a seedling of def may come up at t.
func (d *Domain) wildSpot(def *NatureDef, t Point) bool {
	m := d.Map
	if !m.InBounds(t) || m.Blocked(t) || m.Water(t) || !slices.Contains(def.Biomes, m.Biome(t)) {
		return false
	}
	if d.Claimed(t) || d.resAt[t] != nil || d.standing(t) {
		return false
	}
	if cheb(t, m.WakeSpot()) <= 2 || cheb(t, m.Spawn) <= 2 {
		return false
	}
	crowd := 0
	for y := t.Y - 1; y <= t.Y+1; y++ {
		for x := t.X - 1; x <= t.X+1; x++ {
			n := Point{x, y}
			if d.plots[n] != nil || d.bAt[n] != nil {
				return false // fields and buildings keep a clear margin
			}
			if n != t && d.resAt[n] != nil {
				crowd++
			}
		}
	}
	return crowd <= def.Crowd
}

// pick gathers a mature hand-picked plant (berries, mushrooms, flowers).
func (d *Domain) pick(p *Player, r *ResourceNode) []Event {
	def := r.def
	amount := def.Amount + d.extra(p.mod(ModMaterials)) + d.extra(p.mod(ModPicking))
	if p.mod(ModForestPact) > 0 {
		amount *= 2
	}
	p.Bag[def.Item] += amount
	events := []Event{d.bagEvent(p)}
	if def.Vanishes {
		events = append(events, d.removeNode(r))
	} else {
		r.Depleted, r.Hits = true, 0
		d.schedule(r, d.minutes)
		d.quicken(p, r)
		events = append(events, Event{Msg: resourceMsg(r)})
	}
	return append(events, d.gainXP(p, XPResource)...)
}

// quicken shortens the wait of a node p just depleted, by their talents.
func (d *Domain) quicken(p *Player, r *ResourceNode) {
	if r.GrowAt <= 0 {
		return
	}
	wait := (r.GrowAt - d.minutes) * float64(100-min(maxRegrowCut, p.mod(ModRegrow))) / 100
	if r.def.Picked() && p.mod(ModForestPact) > 0 {
		wait /= 2
	}
	r.GrowAt = d.minutes + wait
}

// clearNode pulls out a young or bare plant with a tool. A young tree or
// bush struck with its own tool gives one of its item; a seedling cut with
// the scythe gives a fibre.
func (d *Domain) clearNode(p *Player, r *ResourceNode, tool string) []Event {
	def := r.def
	switch {
	case r.Depleted:
	case tool == def.Tool && r.blocks() && def.Item != "":
		p.Bag[def.Item]++
	case tool == "faux":
		p.Bag["fibre"]++
	}
	return []Event{d.removeNode(r), d.bagEvent(p)}
}

// canClear reports whether tool pulls the node out rather than strikes it.
func (r *ResourceNode) canClear(tool string) bool {
	def := r.def
	if tool == "" {
		return false
	}
	if r.Depleted {
		return tool == def.Clear // a bare bush; stumps are dug out with the pickaxe
	}
	if r.Stage >= def.Mature() {
		return false
	}
	// Young: its own tool or its clearing tool; the scythe cuts what is still soft.
	return tool == def.Tool || tool == def.Clear || (tool == "faux" && !r.blocks())
}
