package world

import (
	"time"

	"github.com/cdangeard/lostvalley/server/internal/protocol"
)

// Imitation. A summoned creature watches its player: when they do something
// it knows (its species' imite), it takes the job over and keeps doing it on
// its own around them, on tiles of the same kind (more tufts to mow, more
// plants to water…), for free, a few times (mimicRepeats, more with the
// imitation talents) or until nothing of the kind is left nearby. A new
// action it knows replaces the job.

// mimicRepeats is how many times a creature repeats an action it saw.
const mimicRepeats = 5

// mimicRadius is how far from its player a creature looks for work.
const mimicRadius = 3

// mimicAct is what a player's action did, for their creature to copy.
type mimicAct struct {
	kind string // MimicTill, MimicWater…
	at   Point  // the tile the player worked
	item string // MimicSow: the seed
}

// did records what the action being handled did.
func (d *Domain) did(kind string, at Point, item string) {
	d.lastAct = &mimicAct{kind: kind, at: at, item: item}
}

// strikeAction is the action a tool's blow on a resource node counts as.
func strikeAction(tool string) string {
	switch tool {
	case "faux":
		return MimicMow
	case "hache":
		return MimicChop
	case "pioche":
		return MimicMine
	}
	return ""
}

func (d *Domain) canMimic(c *Creature, kind string) bool {
	tm := d.cdef(c).Taming
	if tm == nil || kind == "" {
		return false
	}
	for _, m := range tm.Mimic {
		if m == kind {
			return true
		}
	}
	return false
}

// mowPlot cuts a wild or withered plot with the scythe.
func (d *Domain) mowPlot(p *Player, plot *Plot) []Event {
	if plot.State == protocol.PlotWithered {
		// The dead crop is cut; the soil stays tilled.
		plot.State, plot.Crop, plot.Growth, plot.Neglect = protocol.PlotTilled, "", 0, 0
		return []Event{d.plotEvent(plot)}
	}
	delete(d.plots, plot.At)
	return append([]Event{plotGoneEvent(plot.At)}, d.mowYield(p)...)
}

// mimicFits reports whether the action a could be copied on t.
func (d *Domain) mimicFits(p *Player, a mimicAct, t Point) bool {
	plot := d.plots[t]
	r := d.resAt[t]
	switch a.kind {
	case MimicTill:
		return d.canTill(t)
	case MimicWater:
		return plot != nil && !plot.Watered && (plot.State == protocol.PlotTilled || plot.State == protocol.PlotCrop)
	case MimicSow:
		return plot != nil && plot.State == protocol.PlotTilled && p.Bag[a.item] > 0
	case MimicHarvest:
		return plot != nil && d.ripe(plot)
	case MimicMow:
		if plot != nil && (plot.State == protocol.PlotWild || plot.State == protocol.PlotWithered) {
			return true
		}
		return r != nil && !r.Depleted && r.Mature() && r.def.Tool == "faux"
	case MimicChop, MimicMine:
		tool := map[string]string{MimicChop: "hache", MimicMine: "pioche"}[a.kind]
		return r != nil && !r.Depleted && r.Mature() && r.def.Tool == tool
	}
	return false
}

// mimicTarget is the tile c works on next: one around its player that fits
// the job, the closest to the creature first.
func (d *Domain) mimicTarget(p *Player, c *Creature, a mimicAct) (Point, bool) {
	var best Point
	found := false
	for y := p.Pos.Y - mimicRadius; y <= p.Pos.Y+mimicRadius; y++ {
		for x := p.Pos.X - mimicRadius; x <= p.Pos.X+mimicRadius; x++ {
			t := Point{x, y}
			if t == p.Pos || t == c.Pos || !d.Map.InBounds(t) || !d.mimicFits(p, a, t) {
				continue
			}
			if !found || cheb(t, c.Pos) < cheb(best, c.Pos) ||
				(cheb(t, c.Pos) == cheb(best, c.Pos) && (t.Y < best.Y || (t.Y == best.Y && t.X < best.X))) {
				best, found = t, true
			}
		}
	}
	return best, found
}

// mimic is p's summoned creature seeing p do a: if it knows how, it takes
// the job over.
func (d *Domain) mimic(p *Player, a mimicAct) []Event {
	d.lastAct = nil
	c := d.summoned(p)
	if c == nil || c.Resting || !d.canMimic(c, a.kind) {
		return nil
	}
	job := a
	c.job, c.jobLeft = &job, mimicRepeats+p.mod(ModMimicMore)
	if p.mod(ModBoundSouls) > 0 {
		c.jobLeft *= 2
	}
	return []Event{d.creatureEvent(c)}
}

// mimicTurn is a summoned creature with a job, on its turn: it goes next to
// the closest tile that needs it and does it there. ok is false when it has
// no job.
func (d *Domain) mimicTurn(p *Player, c *Creature) ([]Event, bool) {
	if c.job == nil {
		return nil, false
	}
	t, found := d.mimicTarget(p, c, *c.job)
	if !found || c.jobLeft <= 0 {
		c.job, c.jobLeft = nil, 0
		return []Event{d.creatureEvent(c)}, true
	}
	if cheb(c.Pos, t) <= 1 {
		c.jobLeft--
		c.readyAt = d.ct + 2
		events := d.mimicDo(p, c, *c.job, t, d.lastTick)
		if c.jobLeft <= 0 {
			c.job = nil
			events = append(events, d.creatureEvent(c))
		}
		return events, true
	}
	goals := map[Point]bool{}
	for y := t.Y - 1; y <= t.Y+1; y++ {
		for x := t.X - 1; x <= t.X+1; x++ {
			if n := (Point{x, y}); n != t {
				goals[n] = true
			}
		}
	}
	if step, reached, ok := d.pathStep(c, goals, false); ok && reached {
		return d.moveCreature(c, step), true
	}
	c.job, c.jobLeft = nil, 0 // no way there
	return []Event{d.creatureEvent(c)}, true
}

// mimicDo is c doing a on t, next to it.
func (d *Domain) mimicDo(p *Player, c *Creature, a mimicAct, t Point, now time.Time) []Event {
	c.Facing = dirTo(c.Pos, t)
	events := []Event{d.creatureEvent(c), {Msg: protocol.Mimic{T: protocol.TypeMimic, ID: c.ID, X: t.X, Y: t.Y, Action: a.kind}}}
	switch a.kind {
	case MimicTill:
		np := &Plot{At: t, State: protocol.PlotTilled}
		d.plots[t] = np
		events = append(events, d.plotEvent(np))
	case MimicWater:
		plot := d.plots[t]
		plot.Watered = true
		events = append(events, d.plotEvent(plot))
	case MimicSow:
		events = append(events, d.sow(p, a.item, t, now).Events...)
	case MimicHarvest:
		events = append(events, d.harvest(p, d.plots[t])...)
	case MimicMow:
		if plot := d.plots[t]; plot != nil {
			events = append(events, d.mowPlot(p, plot)...)
		} else {
			events = append(events, d.strike(p, d.resAt[t], now)...)
		}
	case MimicChop, MimicMine:
		events = append(events, d.strike(p, d.resAt[t], now)...)
	}
	return events
}
