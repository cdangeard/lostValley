package world

import (
	"container/heap"

	"github.com/cdangeard/lostvalley/server/internal/protocol"
)

// How wild creatures behave.
//
// Every creature has a den: the tile where it appeared. With nothing to do,
// it strolls around its den (rayonErrance), picking a spot, walking there,
// then idling a little, so the forest edge looks alive without creatures
// jittering on the spot. Edge dwellers only pick spots at the forest edge.
//
// A hostile creature spots a player within its sight (vue) when nothing
// stands between them: trees, rocks, walls and buildings hide the player,
// water and fields do not. Right next to it, nobody goes unnoticed. On
// spotting someone it stops for a beat (a "!" over its head), then gives
// chase. Out of sight, it goes to where it saw its prey last and looks
// around (a "?") for patience ticks before giving up. It also gives up when
// the chase takes it farther than laisse from its den. Having given up, it
// walks home and leaves players alone for a few ticks.
//
// A player is au pas only when a creature is after them and close
// (rayonEngagement), or when a hostile one stands right next to them: one
// can sneak past a creature that has not seen them.
//
// Creatures find their way with A*: other creatures in the way are a
// detour, not a wall, since they move too; with no way to the goal they get
// as close as they can.

// calmTicks is how long a creature that gave up a chase leaves players alone.
const calmTicks = 6

func (d *Domain) sight(c *Creature) int {
	if s := d.cdef(c).Sight; s > 0 {
		return s
	}
	return d.content.Combat.Sight
}

func (d *Domain) leash(c *Creature) int {
	if l := d.cdef(c).Leash; l > 0 {
		return l
	}
	return d.content.Combat.Leash
}

func (d *Domain) patience(c *Creature) int {
	if p := d.cdef(c).Patience; p > 0 {
		return p
	}
	return d.content.Combat.Patience
}

// hidesSight reports whether t stands between a creature and what it looks at.
func (d *Domain) hidesSight(t Point) bool {
	if !d.Map.InBounds(t) {
		return true
	}
	if d.Map.Blocked(t) && !d.Map.Water(t) {
		return true
	}
	if r := d.resAt[t]; r != nil && r.blocks() {
		return true
	}
	if b := d.bAt[t]; b != nil && b.Kind != BuildingFence {
		return true
	}
	return false
}

// lineOfSight reports whether nothing hides b from a (the end tiles do not count).
func (d *Domain) lineOfSight(a, b Point) bool {
	dx, dy := abs(b.X-a.X), -abs(b.Y-a.Y)
	sx, sy := 1, 1
	if a.X > b.X {
		sx = -1
	}
	if a.Y > b.Y {
		sy = -1
	}
	err := dx + dy
	x, y := a.X, a.Y
	for {
		if x == b.X && y == b.Y {
			return true
		}
		if (x != a.X || y != a.Y) && d.hidesSight(Point{x, y}) {
			return false
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x += sx
		}
		if e2 <= dx {
			err += dx
			y += sy
		}
	}
}

// sees reports whether c can see p from where it stands, r tiles at most.
func (d *Domain) sees(c *Creature, p *Player, r int) bool {
	if !d.awake(p) {
		return false
	}
	if s := p.mod(ModStealth); s > 0 {
		r = max(min(r, 2), r-s)
	}
	if p.mod(ModMistChild) > 0 {
		if d.Map.Mist(p.Pos) {
			r = 1
		} else {
			r += 2
		}
	}
	if s := d.content.Mist.CreatureSight; s > 0 && d.inMist(c.Pos, p.Pos) {
		r = min(r, s) // the mist hides them from each other
	}
	dist := cheb(c.Pos, p.Pos)
	return dist <= 1 || (dist <= r && d.lineOfSight(c.Pos, p.Pos))
}

// lookout is the player c spots now, or nil. A creature already after
// someone keeps them in view a little farther than it spots.
func (d *Domain) lookout(c *Creature, sight int) *Player {
	if c.Prey != "" {
		if p := d.players[c.Prey]; p != nil && d.sees(c, p, sight+2) {
			return p
		}
	}
	var best *Player
	for _, p := range d.sortedPlayers() {
		if !d.sees(c, p, sight) {
			continue
		}
		if d.ct < c.calmUntil && cheb(c.Pos, p.Pos) > 1 {
			continue // it just gave up: it lets them be unless they come right up to it
		}
		if best == nil || cheb(p.Pos, c.Pos) < cheb(best.Pos, c.Pos) {
			best = p
		}
	}
	return best
}

// spotted makes c go after p. It stops a beat the first time, so the
// player sees the "!" before it comes.
func (d *Domain) spotted(c *Creature, p *Player) (beat bool) {
	first := c.Prey != p.ID
	c.Prey, c.lastSeen, c.lostFor = p.ID, p.Pos, 0
	c.Alert = protocol.AlertSpotted
	c.roamTo = nil
	return first
}

// giveUp ends a chase: c walks home and leaves players alone for a while.
func (d *Domain) giveUp(c *Creature) []Event {
	c.Prey, c.Alert, c.lostFor = "", "", 0
	c.calmUntil = d.ct + calmTicks
	den := c.Den
	c.roamTo = &den
	c.readyAt = d.ct + 1
	return []Event{d.creatureEvent(c)}
}

// hunt is a hostile creature's turn when it is not busy with a warned blow.
func (d *Domain) hunt(c *Creature) []Event {
	def := d.cdef(c)
	sight := d.sight(c)
	crop := (*Plot)(nil)
	if c.Wave {
		crop = d.nearestCrop(c)
		if crop != nil {
			sight = min(sight, 3) // a pest is busy with the crops unless someone comes close
		}
	}
	if p := d.lookout(c, sight); p != nil {
		if d.spotted(c, p) {
			c.Facing = dirTo(c.Pos, p.Pos)
			c.readyAt = d.ct + 1
			return []Event{d.creatureEvent(c)}
		}
		if !c.Wave && cheb(c.Pos, c.Den) > d.leash(c) && cheb(c.Pos, p.Pos) > 1 {
			return d.giveUp(c) // too far from home
		}
		return d.strikeOrGo(c, p.Pos)
	}
	if c.Prey != "" {
		// Lost from sight: look where it was seen last.
		c.lostFor++
		if c.Alert != protocol.AlertSearching {
			c.Alert = protocol.AlertSearching
		}
		if c.Pos == c.lastSeen || c.lostFor > d.patience(c) {
			return d.giveUp(c)
		}
		events := d.stepToward(c, map[Point]bool{c.lastSeen: true})
		if len(events) == 0 {
			events = []Event{d.creatureEvent(c)} // show the "?"
		}
		return events
	}
	// A tamed creature standing right there gets bitten.
	if pet := d.petNear(c.Pos, 1); pet != nil {
		if tiles, dir := d.attackFrom(c, pet.Pos); tiles != nil {
			return d.warn(c, tiles, dir, def.Attack.Damage)
		}
	}
	if c.Wave {
		if crop != nil {
			if cheb(crop.At, c.Pos) <= 1 && (crop.At == c.Pos || crop.At.X == c.Pos.X || crop.At.Y == c.Pos.Y) {
				return d.eat(c, crop)
			}
			goals := adjacentGoals(crop.At)
			goals[crop.At] = true
			return d.stepToward(c, goals)
		}
		// Nothing left to eat: it roams the fields, wide awake.
		if p := d.lookout(c, sight*2); p != nil {
			d.spotted(c, p)
			return d.strikeOrGo(c, p.Pos)
		}
	}
	return d.roam(c)
}

// strikeOrGo marks the blow when target is in reach, or walks to it.
func (d *Domain) strikeOrGo(c *Creature, target Point) []Event {
	if tiles, dir := d.attackFrom(c, target); tiles != nil {
		return d.warn(c, tiles, dir, d.cdef(c).Attack.Damage)
	}
	return d.stepToward(c, adjacentGoals(target))
}

// warn shows the tiles c will hit on its next turn.
func (d *Domain) warn(c *Creature, tiles []Point, dir string, dmg int) []Event {
	c.Facing = dir
	c.Warn = tiles
	c.warnDmg = dmg
	c.Burrowed = false // it comes up to strike
	c.readyAt = d.ct + d.cdef(c).Attack.Windup
	return []Event{d.creatureEvent(c)}
}

// provoked is a creature hit by p: whatever it was doing, it is after p now.
func (d *Domain) provoked(c *Creature, p *Player) {
	if d.hostile(c) {
		d.spotted(c, p)
		c.calmUntil = 0
	}
}

// ---------- strolling ----------

// roam is a calm creature's turn: walk to a spot near its den, idle, again.
func (d *Domain) roam(c *Creature) []Event {
	def := d.cdef(c)
	pause := func() []Event {
		c.readyAt = d.ct + def.MoveTicks + 1 + d.rng.Intn(4)
		return nil
	}
	r := d.content.Combat.Roam
	if c.roamTo == nil && cheb(c.Pos, c.Den) > r+2 {
		den := c.Den // strayed: home first
		c.roamTo = &den
	}
	if c.roamTo == nil {
		if d.rng.Float64() < 0.45 {
			return pause()
		}
		edge := !c.Wave && d.Map.Edge(c.Den)
		for try := 0; try < 8; try++ {
			t := Point{c.Den.X + d.rng.Intn(2*r+1) - r, c.Den.Y + d.rng.Intn(2*r+1) - r}
			if t != c.Pos && d.passable(c, t, false) && (!edge || d.Map.Edge(t)) {
				c.roamTo = &t
				break
			}
		}
		if c.roamTo == nil {
			return pause()
		}
	}
	goal := *c.roamTo
	if c.Pos == goal || (goal == c.Den && cheb(c.Pos, goal) <= 1) {
		c.roamTo = nil
		return pause()
	}
	step, reached, ok := d.pathStep(c, map[Point]bool{goal: true}, false)
	if !ok || (!reached && d.rng.Float64() < 0.3) {
		c.roamTo = nil // no way there now: another time
		return pause()
	}
	events := d.moveCreature(c, step)
	c.readyAt = d.ct + def.MoveTicks + 1 // a stroll, not a run
	return events
}

// ---------- finding the way ----------

// passable reports whether c may step onto t now. ignoreFences finds the
// way a creature would take if fences were not there.
func (d *Domain) passable(c *Creature, t Point, ignoreFences bool) bool {
	if !d.Map.InBounds(t) || d.creatureAt(t) != nil || d.occupied(t) || d.villagerAt(t) != nil {
		return false
	}
	return d.terrainOK(c, t, ignoreFences)
}

// terrainOK is passable without who stands where.
func (d *Domain) terrainOK(c *Creature, t Point, ignoreFences bool) bool {
	if !d.Map.InBounds(t) {
		return false
	}
	trait := d.cdef(c).Trait
	if trait == TraitFly {
		// Over trees, water and fences, but not through the walls of a house.
		// Scarecrows keep wild ones away, not tamed ones.
		return (c.Owner != "" || !d.scared(t)) && (!d.Map.Blocked(t) || d.Map.Water(t))
	}
	if d.Map.Blocked(t) {
		return false
	}
	if r := d.resAt[t]; r != nil && r.blocks() {
		return false
	}
	if b := d.bAt[t]; b != nil {
		fence := b.Kind == BuildingFence
		return fence && (ignoreFences || (trait == TraitBurrow && c.Burrowed))
	}
	return true
}

// pathNodes bounds one search: the valley is 128×112, a detour around the
// pond fits well within.
const pathNodes = 3000

type pathNode struct {
	at        Point
	g, f      int
	first     Point
	index     int
	heuristic int
}

type pathHeap []*pathNode

func (h pathHeap) Len() int { return len(h) }
func (h pathHeap) Less(i, j int) bool {
	if h[i].f != h[j].f {
		return h[i].f < h[j].f
	}
	return h[i].heuristic < h[j].heuristic
}
func (h pathHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i]; h[i].index = i; h[j].index = j }
func (h *pathHeap) Push(x any)   { n := x.(*pathNode); n.index = len(*h); *h = append(*h, n) }
func (h *pathHeap) Pop() any {
	old := *h
	n := old[len(old)-1]
	*h = old[:len(old)-1]
	return n
}

// pathStep is c's first step on the shortest way (A*) to any goal. reached
// is false when no way leads there and the step only brings c closer. The
// first step must be free now; farther on, a tile someone stands on costs a
// detour instead of closing the way, since they will have moved.
func (d *Domain) pathStep(c *Creature, goals map[Point]bool, ignoreFences bool) (step Point, reached, ok bool) {
	if len(goals) == 0 {
		return Point{}, false, false
	}
	gl := make([]Point, 0, len(goals))
	for g := range goals {
		gl = append(gl, g)
	}
	h := func(p Point) int {
		best := 1 << 30
		for _, g := range gl {
			if m := abs(g.X-p.X) + abs(g.Y-p.Y); m < best {
				best = m
			}
		}
		return best
	}
	dirs := []string{protocol.Up, protocol.Down, protocol.Left, protocol.Right}
	open := &pathHeap{}
	best := map[Point]int{c.Pos: 0}
	closest, closestH := (*pathNode)(nil), h(c.Pos)
	for _, dir := range dirs {
		t := c.Pos.Step(dir)
		if !d.passable(c, t, ignoreFences) {
			continue
		}
		n := &pathNode{at: t, g: 1, first: t, heuristic: h(t)}
		n.f = n.g + n.heuristic
		best[t] = 1
		heap.Push(open, n)
	}
	for expanded := 0; open.Len() > 0 && expanded < pathNodes; expanded++ {
		n := heap.Pop(open).(*pathNode)
		if n.g > best[n.at] {
			continue
		}
		if goals[n.at] {
			return n.first, true, true
		}
		if n.heuristic < closestH {
			closest, closestH = n, n.heuristic
		}
		for _, dir := range dirs {
			t := n.at.Step(dir)
			if !d.terrainOK(c, t, ignoreFences) {
				continue
			}
			cost := 1
			if d.creatureAt(t) != nil || d.villagerAt(t) != nil || (d.occupied(t) && !goals[t]) {
				cost = 4
			}
			g := n.g + cost
			if old, seen := best[t]; seen && old <= g {
				continue
			}
			best[t] = g
			m := &pathNode{at: t, g: g, first: n.first, heuristic: h(t)}
			m.f = g + m.heuristic
			heap.Push(open, m)
		}
	}
	if closest != nil {
		return closest.first, false, true
	}
	return Point{}, false, false
}

// stepToward moves c one tile along the way to any goal tile. A walker
// walled in by fences attacks the fence in its way; with no way at all, it
// gets as close as it can.
func (d *Domain) stepToward(c *Creature, goals map[Point]bool) []Event {
	def := d.cdef(c)
	if goals[c.Pos] {
		c.readyAt = d.ct + 1
		return nil
	}
	step, reached, ok := d.pathStep(c, goals, false)
	if ok && reached {
		return d.moveCreature(c, step)
	}
	if fstep, freached, fok := d.pathStep(c, goals, true); fok && freached {
		if b := d.bAt[fstep]; b != nil && b.Kind == BuildingFence {
			c.Facing = dirTo(c.Pos, fstep)
			c.Warn = []Point{fstep}
			c.warnDmg = def.Attack.Damage
			c.Burrowed = false
			c.readyAt = d.ct + def.Attack.Windup
			return []Event{d.creatureEvent(c)}
		}
		return d.moveCreature(c, fstep) // walk up to the fence first
	}
	if ok {
		return d.moveCreature(c, step)
	}
	c.readyAt = d.ct + def.MoveTicks // boxed in for now: wait
	return nil
}
