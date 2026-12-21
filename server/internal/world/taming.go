package world

import (
	"math"
	"strconv"

	"github.com/cdangeard/lostvalley/server/internal/protocol"
)

// Taming. Creatures are won over step by step, then captured in a card.
//
// Some species of the forest (the "faune" in contenu.json) can be tamed.
// Each has its steps (etapes), done in order: wear it down without killing
// it (soumettre, hostile species only), give it something it eats (nourrir),
// walk a number of tiles with it at your side (marcher), bring it to water
// (boire). From its first step on it follows the player taming it. Hitting
// a calm creature makes it forget the steps done (a subdued one stays
// subdued). Once every step is done, E captures it into the first free card.
//
// A player has a few card slots (cartes). Shift+number summons the creature
// of a card at their side; only one is out at a time, and summoning it again
// sends it back. A summoned creature copies some of its player's actions on
// a neighbouring tile (imite: mowing, harvesting, watering…), and fights
// beside them if combattre is one of them. Led to its habitat, E installs it
// there instead: a production creature fed during the day leaves something
// in it each morning, a guard watches over it. A captured creature never
// dies: worn out, it rests until morning.

// Reasons specific to taming.
const (
	ReasonNotHungry  = "not_hungry"
	ReasonGreenThumb = "green_thumb" // Main verte: the watering can no longer waters
	ReasonTired      = "tired"       // that creature is worn out until morning
)

func toolSuffix(tool string) string {
	if tool == "" {
		return ""
	}
	return string(tool[0]-'a'+'A') + tool[1:]
}

// night reports whether it is night: nocturnal creatures are out.
func (d *Domain) night() bool {
	m := d.MinuteOfDay()
	return m >= d.content.Taming.NightHour*60 || m < d.content.Time.WakeHour*60
}

// creatureMaxHP is a creature's health; tamed ones get their player's talents.
func (d *Domain) creatureMaxHP(c *Creature) int {
	if o := d.players[c.Owner]; o != nil {
		return d.petMaxHP(o, c.Kind)
	}
	return d.cdef(c).HP
}

func (d *Domain) isHabitat(kind string) bool {
	for _, cr := range d.content.Creatures {
		if cr.Taming != nil && cr.Taming.Habitat == kind {
			return true
		}
	}
	return false
}

// resident is the tamed creature living in b, or nil.
func (d *Domain) resident(b *Building) *Creature {
	for _, c := range d.creatures {
		if c.Owner != "" && c.Home == b.ID {
			return c
		}
	}
	return nil
}

// freeHabitat is a building of the given kind with nobody living in it.
func (d *Domain) freeHabitat(kind string) *Building {
	for _, b := range d.sortedBuildings() {
		if b.Kind == kind && d.resident(b) == nil {
			return b
		}
	}
	return nil
}

// petNear is the nearest tamed creature within r of at, or nil.
func (d *Domain) petNear(at Point, r int) *Creature {
	var best *Creature
	for _, c := range d.sortedCreatures() {
		if c.Owner != "" && !c.Resting && cheb(c.Pos, at) <= r && (best == nil || cheb(c.Pos, at) < cheb(best.Pos, at)) {
			best = c
		}
	}
	return best
}

// summoned is the creature p has out at their side, or nil.
func (d *Domain) summoned(p *Player) *Creature {
	for _, c := range d.sortedCreatures() {
		if c.Owner == p.ID && c.Mode == protocol.ModeFollow {
			return c
		}
	}
	return nil
}

// trailers are the creatures that walk with p: the one summoned, and the
// wild ones p is taming.
func (d *Domain) trailers(p *Player) []*Creature {
	var out []*Creature
	for _, c := range d.sortedCreatures() {
		if (c.Owner == p.ID && c.Mode == protocol.ModeFollow) || d.tamerOf(c) == p {
			out = append(out, c)
		}
	}
	return out
}

// petsAfterTalents keeps captured creatures' health within what p's talents allow.
func (d *Domain) petsAfterTalents(p *Player) []Event {
	var events []Event
	for _, c := range d.sortedCreatures() {
		if c.Owner == p.ID && c.HP > d.creatureMaxHP(c) {
			c.HP = d.creatureMaxHP(c)
			events = append(events, d.creatureEvent(c))
		}
	}
	for _, card := range p.Cards {
		if card != nil && card.Out == "" {
			card.HP = min(card.HP, d.petMaxHP(p, card.Kind))
		}
	}
	return append(events, d.cardsEvent(p))
}

func notice(to, code, arg string) Event {
	return Event{To: to, Msg: protocol.Notice{T: protocol.TypeNotice, Code: code, Arg: arg}}
}

// ---------- what players do to creatures ----------

// useOnCreature is E facing a creature. ok is false when nothing happens,
// so the rest of Use goes on.
func (d *Domain) useOnCreature(p *Player, c *Creature, item string) (Result, bool) {
	tm := d.cdef(c).Taming
	if tm == nil {
		return Result{}, false
	}
	if c.Owner == p.ID {
		if tm.Diet[item] > 0 && p.Bag[item] > 0 {
			return d.feedPet(p, c, item), true
		}
		if c.Mode == protocol.ModeHome {
			return d.summon(p, c.Card), true // it leaves its habitat to come along
		}
		return Result{}, false
	}
	if c.Owner != "" || d.hostile(c) {
		return Result{}, false
	}
	return d.tameWild(p, c, item)
}

func (d *Domain) hungry(c *Creature) bool {
	return c.ateAt == 0 || d.minutes-c.ateAt >= float64(d.content.Taming.AppetiteMins)
}

// tamingStep is the step c is at, or nil when every step is done.
func (d *Domain) tamingStep(c *Creature) *TamingStep {
	tm := d.cdef(c).Taming
	if tm == nil || c.Step >= len(tm.Steps) {
		return nil
	}
	return &tm.Steps[c.Step]
}

// firstStep is where a calm creature's taming starts over: a subdued one
// stays subdued.
func (d *Domain) firstStep(c *Creature) int {
	if st := d.cdef(c).Taming.Steps; len(st) > 0 && st[0].Kind == StepSubdue && c.Submissive {
		return 1
	}
	return 0
}

// tameWild is E on a calm wild creature: the next step if it is a meal it
// accepts, or the capture once every step is done.
func (d *Domain) tameWild(p *Player, c *Creature, item string) (Result, bool) {
	tm := d.cdef(c).Taming
	if c.Tamer != "" && c.Tamer != p.ID {
		if t := d.players[c.Tamer]; t != nil && t.Online {
			return Result{OK: true, Events: []Event{notice(p.ID, protocol.NoticeTaken, t.Name)}}, true
		}
		// Whoever started left: it is anyone's to win over again.
		c.Tamer, c.Step, c.Walked = "", d.firstStep(c), 0
	}
	st := d.tamingStep(c)
	if st == nil {
		return d.capture(p, c), true
	}
	if st.Kind == StepFeed && st.Accepts(item, tm.Diet) && p.Bag[item] > 0 {
		p.Bag[item]--
		c.ateAt, c.hungerBack = d.minutes, false
		events := append([]Event{d.bagEvent(p)}, d.gainXP(p, XPFeed)...)
		return Result{OK: true, Events: append(events, d.advanceTaming(p, c)...)}, true
	}
	if item == "" || tm.Diet[item] > 0 {
		return Result{OK: true, Events: []Event{notice(p.ID, protocol.NoticeNotYet, c.Kind)}}, true
	}
	return Result{}, false
}

// advanceTaming marks c's current step done by p.
func (d *Domain) advanceTaming(p *Player, c *Creature) []Event {
	c.Step++
	c.Walked = 0
	c.Tamer = p.ID
	code := protocol.NoticeStep
	if d.tamingStep(c) == nil {
		code = protocol.NoticeTamed
	}
	return []Event{d.creatureEvent(c), notice(p.ID, code, c.Kind)}
}

// walkNeeded is how many tiles p must walk for a marcher step; talents shorten it.
func (d *Domain) walkNeeded(p *Player, st *TamingStep) int {
	return max(1, st.Tiles*(100-min(90, p.mod(ModTrust)))/100)
}

// tamingWalk counts p's step for the creatures p is taming that walk by
// their side, and checks whether they were brought to water.
func (d *Domain) tamingWalk(p *Player) []Event {
	var events []Event
	for _, c := range d.sortedCreatures() {
		if c.Tamer != p.ID || c.Owner != "" {
			continue
		}
		if st := d.tamingStep(c); st != nil && st.Kind == StepWalk && cheb(c.Pos, p.Pos) <= 3 {
			c.Walked++
			if c.Walked >= d.walkNeeded(p, st) {
				events = append(events, d.advanceTaming(p, c)...)
			} else {
				events = append(events, d.creatureEvent(c))
			}
		}
		events = append(events, d.tamingDrink(c)...)
	}
	return events
}

// tamingDrink is a creature being tamed reaching water: it drinks.
func (d *Domain) tamingDrink(c *Creature) []Event {
	st := d.tamingStep(c)
	t := d.players[c.Tamer]
	if st == nil || st.Kind != StepDrink || t == nil || !d.nearWater(c.Pos) {
		return nil
	}
	return d.advanceTaming(t, c)
}

// wantsWater reports whether c, being tamed by p and due to drink, sees
// water by p's side that it has not reached yet.
func (d *Domain) wantsWater(c *Creature, p *Player) bool {
	st := d.tamingStep(c)
	return st != nil && st.Kind == StepDrink && c.Tamer == p.ID && !d.nearWater(c.Pos) && len(d.waterSpots(c, p)) > 0
}

// waterSpots are the tiles by p where c could stand and drink.
func (d *Domain) waterSpots(c *Creature, p *Player) map[Point]bool {
	spots := map[Point]bool{}
	for y := p.Pos.Y - 2; y <= p.Pos.Y+2; y++ {
		for x := p.Pos.X - 2; x <= p.Pos.X+2; x++ {
			t := Point{x, y}
			if t != p.Pos && d.standable(c, t) && !d.Map.Blocked(t) && d.nearWater(t) {
				spots[t] = true
			}
		}
	}
	return spots
}

func (d *Domain) nearWater(at Point) bool {
	for y := at.Y - 1; y <= at.Y+1; y++ {
		for x := at.X - 1; x <= at.X+1; x++ {
			if d.Map.Water(Point{x, y}) {
				return true
			}
		}
	}
	return false
}

// tamerOf is the online player a wild creature is following while being
// tamed, if they are not too far.
func (d *Domain) tamerOf(c *Creature) *Player {
	if c.Tamer == "" || c.Owner != "" {
		return nil
	}
	t := d.players[c.Tamer]
	if t == nil || !d.awake(t) || cheb(c.Pos, t.Pos) > 2*followDistance {
		return nil
	}
	return t
}

// tamingFollow is the turn of a wild creature being tamed: it keeps close
// to its tamer. ok is false when it has nobody to follow.
func (d *Domain) tamingFollow(c *Creature) ([]Event, bool) {
	t := d.tamerOf(c)
	if t == nil {
		return nil, false
	}
	c.readyAt = d.ct + d.cdef(c).MoveTicks
	goals := followSpots(t)
	if d.wantsWater(c, t) {
		goals = d.waterSpots(c, t)
	} else if cheb(c.Pos, t.Pos) <= 2 {
		return nil, true
	}
	if step, reached, ok := d.pathStep(c, goals, false); ok && reached {
		events := d.moveCreature(c, step)
		return append(events, d.tamingDrink(c)...), true
	}
	return nil, true
}

// capture puts a creature whose steps are all done into p's first free card.
func (d *Domain) capture(p *Player, c *Creature) Result {
	slot := d.freeCard(p)
	if slot < 0 {
		return Result{OK: true, Events: []Event{notice(p.ID, protocol.NoticeNoCard, "")}}
	}
	maxHP := d.petMaxHP(p, c.Kind)
	p.Cards[slot] = &Card{Kind: c.Kind, HP: maxHP}
	events := []Event{d.removeCreature(c, protocol.GoneCaptured), d.cardsEvent(p), notice(p.ID, protocol.NoticeCaptured, c.Kind)}
	return Result{OK: true, Events: append(events, d.gainXP(p, XPTame)...)}
}

// feedPet keeps a captured creature happy: a production creature only gives
// something the morning after a day it was fed. A meal also heals.
func (d *Domain) feedPet(p *Player, c *Creature, item string) Result {
	if !d.hungry(c) {
		return Result{OK: true, Events: []Event{notice(p.ID, protocol.NoticeFull, c.Kind)}}
	}
	p.Bag[item]--
	c.ateAt, c.hungerBack = d.minutes, false
	c.Fed = true
	c.HP = min(d.creatureMaxHP(c), c.HP+2)
	events := []Event{d.bagEvent(p), d.creatureEvent(c), notice(p.ID, protocol.NoticeFed, c.Kind)}
	return Result{OK: true, Events: append(events, d.gainXP(p, XPFeed)...)}
}

// afterHit is what a blow that did not kill does to a wild creature's taming.
func (d *Domain) afterHit(p *Player, c *Creature, dmg int) []Event {
	tm := d.cdef(c).Taming
	if tm == nil || c.Owner != "" {
		return nil
	}
	if !d.hostile(c) {
		if first := d.firstStep(c); c.Step > first || c.Tamer != "" {
			c.Step, c.Walked, c.Tamer = first, 0, ""
			return []Event{notice(p.ID, protocol.NoticeScared, c.Kind)}
		}
		return nil
	}
	if tm.Submission > 0 && !c.Submissive && c.HP <= int(math.Ceil(float64(d.creatureMaxHP(c))*tm.Submission)) {
		c.Submissive = true
		c.Warn = nil
		c.Prey, c.Alert = "", ""
		events := []Event{notice(p.ID, protocol.NoticeSubdued, c.Kind)}
		if st := d.tamingStep(c); st != nil && st.Kind == StepSubdue {
			c.Step, c.Tamer = c.Step+1, p.ID
		}
		return events
	}
	return nil
}

// swapWithPet lets a player walk through a captured creature, or one they are taming: they trade
// places, so a companion never stands in the way.
func (d *Domain) swapWithPet(p *Player, pet *Creature) bool {
	if pet.Owner == "" && pet.Tamer != p.ID {
		return false
	}
	target := pet.Pos
	if r := d.resAt[target]; d.Map.Blocked(target) || d.bAt[target] != nil || (r != nil && r.blocks()) {
		return false
	}
	pet.Pos, p.Pos = p.Pos, target
	d.explore(p)
	pet.Facing = dirTo(target, pet.Pos)
	return true
}

// followSpots are where a follower likes to be: next to its player, but
// never in the three tiles ahead of them, where they are about to walk.
func followSpots(o *Player) map[Point]bool {
	ahead := o.Pos.Step(o.Facing)
	l, r := sideDirs(o.Facing)
	spots := map[Point]bool{}
	for y := o.Pos.Y - 1; y <= o.Pos.Y+1; y++ {
		for x := o.Pos.X - 1; x <= o.Pos.X+1; x++ {
			t := Point{x, y}
			if t != o.Pos && t != ahead && t != ahead.Step(l) && t != ahead.Step(r) {
				spots[t] = true
			}
		}
	}
	return spots
}

// behind is the tile at p's back.
func behind(o *Player) Point {
	switch o.Facing {
	case protocol.Up:
		return o.Pos.Step(protocol.Down)
	case protocol.Down:
		return o.Pos.Step(protocol.Up)
	case protocol.Left:
		return o.Pos.Step(protocol.Right)
	}
	return o.Pos.Step(protocol.Left)
}

// followDistance: past it, a follower that fell behind catches up off screen.
const followDistance = 8

// petsTrail is the creatures walking with p keeping up with their step
// outside combat: they walk behind at once, instead of waiting for their
// turn. Then the steps walked with creatures being tamed are counted.
func (d *Domain) petsTrail(p *Player) []Event {
	var events []Event
	for _, c := range d.trailers(p) {
		if c.Resting || len(c.Warn) > 0 || d.foeNear(p.Pos, d.content.Taming.FollowerRadius) != nil {
			continue
		}
		dist := cheb(c.Pos, p.Pos)
		if c.job != nil && dist <= mimicRadius+1 {
			continue // busy with its job nearby
		}
		switch {
		case dist > followDistance:
			d.teleport(c, behind(p))
			events = append(events, d.creatureEvent(c))
		case d.wantsWater(c, p):
			if step, reached, ok := d.pathStep(c, d.waterSpots(c, p), false); ok && reached {
				events = append(events, d.moveCreature(c, step)...)
			}
		case dist > 2:
			if step, reached, ok := d.pathStep(c, followSpots(p), false); ok && reached {
				events = append(events, d.moveCreature(c, step)...)
			}
		}
	}
	return append(events, d.tamingWalk(p)...)
}

// ---------- captured creatures out of their card ----------

// homeSpot is where a tamed creature stays: by its habitat, or by the bed.
func (d *Domain) homeSpot(c *Creature) Point {
	b := d.buildings[c.Home]
	if b == nil {
		return d.Map.WakeSpot()
	}
	// The first free tile around the building, from below, then the sides.
	var ring []Point
	for x := b.At.X - 1; x <= b.At.X+b.W; x++ {
		ring = append(ring, Point{x, b.At.Y + b.H})
	}
	for y := b.At.Y + b.H - 1; y >= b.At.Y; y-- {
		ring = append(ring, Point{b.At.X - 1, y}, Point{b.At.X + b.W, y})
	}
	for x := b.At.X - 1; x <= b.At.X+b.W; x++ {
		ring = append(ring, Point{x, b.At.Y - 1})
	}
	for _, t := range ring {
		if d.standable(c, t) {
			return t
		}
	}
	return ring[0]
}

// standable reports whether c could stand on t, ignoring other creatures.
func (d *Domain) standable(c *Creature, t Point) bool {
	if !d.Map.InBounds(t) || d.bAt[t] != nil {
		return false
	}
	fly := d.cdef(c).Trait == TraitFly
	if d.Map.Blocked(t) {
		return fly && d.Map.Water(t)
	}
	if r := d.resAt[t]; r != nil && r.blocks() {
		return fly
	}
	return true
}

// teleport puts c on the free tile nearest to near (it walked there off screen).
func (d *Domain) teleport(c *Creature, near Point) {
	for r := 0; r <= 4; r++ {
		for y := near.Y - r; y <= near.Y+r; y++ {
			for x := near.X - r; x <= near.X+r; x++ {
				t := Point{x, y}
				if cheb(t, near) != r || t == c.Pos {
					continue
				}
				if d.standable(c, t) && !d.occupied(t) && d.creatureAt(t) == nil {
					c.Pos = t
					return
				}
			}
		}
	}
}

// petAct is a captured creature's turn, summoned or installed.
func (d *Domain) petAct(c *Creature) []Event {
	def := d.cdef(c)
	o := d.players[c.Owner]
	c.readyAt = d.ct + def.MoveTicks
	if o == nil {
		return nil
	}
	if c.Mode == protocol.ModeFollow {
		if !d.awake(o) {
			return d.recall(o, c)
		}
		if d.canMimic(c, MimicFight) {
			if foe := d.foeNear(o.Pos, d.content.Taming.FollowerRadius); foe != nil {
				return d.petFight(c, foe)
			}
		}
		dist := cheb(c.Pos, o.Pos)
		if dist <= mimicRadius+1 {
			if events, ok := d.mimicTurn(o, c); ok {
				return events
			}
		}
		switch {
		case dist > followDistance:
			d.teleport(c, behind(o))
			return []Event{d.creatureEvent(c)}
		case dist > 2:
			return d.petStep(c, followSpots(o), behind(o))
		}
		c.readyAt = d.ct + 1
		return nil
	}
	// Installed in its habitat.
	if b := d.buildings[c.Home]; b == nil || b.Kind != def.Taming.Habitat {
		return d.recall(o, c) // its habitat is gone: back in its card
	}
	home := d.homeSpot(c)
	if c.Resting {
		if c.Pos != home && cheb(c.Pos, home) > 1 {
			d.teleport(c, home)
			return []Event{d.creatureEvent(c)}
		}
		c.readyAt = d.ct + 4
		return nil
	}
	if def.Taming.Role == RoleGuard {
		if foe := d.foeNear(home, d.content.Taming.GuardRadius); foe != nil {
			return d.petFight(c, foe)
		}
	}
	if cheb(c.Pos, home) > 2 {
		goals := adjacentGoals(home)
		goals[home] = true
		return d.petStep(c, goals, home)
	}
	// Idle by its home: a step now and then.
	c.readyAt = d.ct + def.MoveTicks + 2
	if d.rng.Float64() > 0.3 {
		return nil
	}
	dirs := []string{protocol.Up, protocol.Down, protocol.Left, protocol.Right}
	t := c.Pos.Step(dirs[d.rng.Intn(4)])
	if cheb(t, home) > 2 || !d.passable(c, t, false) {
		return nil
	}
	return d.moveCreature(c, t)
}

// petStep walks c toward a goal; with no way through (fences…), it finds its
// way around off screen.
func (d *Domain) petStep(c *Creature, goals map[Point]bool, near Point) []Event {
	if step, reached, ok := d.pathStep(c, goals, false); ok && reached {
		return d.moveCreature(c, step)
	}
	d.teleport(c, near)
	return []Event{d.creatureEvent(c)}
}

// foeNear is the nearest hostile creature within r of at that a tamed
// creature could reach (not underground).
func (d *Domain) foeNear(at Point, r int) *Creature {
	var best *Creature
	for _, c := range d.sortedCreatures() {
		if !d.hostile(c) || c.Burrowed || cheb(c.Pos, at) > r {
			continue
		}
		if best == nil || cheb(c.Pos, at) < cheb(best.Pos, at) {
			best = c
		}
	}
	return best
}

// petFight attacks foe if it is in reach, or goes for it.
func (d *Domain) petFight(c, foe *Creature) []Event {
	def := d.cdef(c)
	tiles, dir := d.attackFrom(c, foe.Pos)
	if tiles == nil {
		return d.petStep(c, adjacentGoals(foe.Pos), c.Pos)
	}
	c.Facing = dir
	c.readyAt = d.ct + def.Attack.Windup + 1
	events := []Event{d.creatureEvent(c)}
	for _, t := range tiles {
		if target := d.creatureAt(t); target != nil && d.hostile(target) && !target.Burrowed {
			events = append(events, d.petStrike(c, target)...)
		}
	}
	return events
}

// petStrike is a tamed creature's blow: its damage plus its player's
// talents, tripled for a Meneur de meute, and never fully stopped by armour.
func (d *Domain) petStrike(c, target *Creature) []Event {
	o := d.players[c.Owner]
	dmg := d.cdef(c).Attack.Damage
	if o != nil {
		dmg += o.mod(ModPetDamage)
		if o.mod(ModPackLeader) > 0 {
			dmg *= 3
		}
	}
	dmg = max(1, dmg-target.Armor)
	target.HP -= dmg
	events := []Event{{Msg: protocol.Hit{T: protocol.TypeHit, Target: protocol.HitCreature, ID: strconv.Itoa(target.ID), X: target.Pos.X, Y: target.Pos.Y, Amount: dmg}}}
	if target.HP > 0 {
		if o != nil {
			events = append(events, d.afterHit(o, target, dmg)...)
		}
		return append(events, d.creatureEvent(target))
	}
	if o != nil && o.Online {
		events = append(events, d.loot(o, d.cdef(target))...)
		events = append(events, d.gainXP(o, XPCreature)...)
	}
	return append(events, d.removeCreature(target, protocol.GoneKilled))
}

// hurtPet is a blow on a captured creature. Worn out, a summoned one goes
// back into its card, an installed one rests at home, until morning.
func (d *Domain) hurtPet(c *Creature, dmg int) []Event {
	if o := d.players[c.Owner]; o != nil && dmg > 0 {
		dmg = max(1, dmg-o.mod(ModPetArmor))
	}
	c.HP -= dmg
	events := []Event{{Msg: protocol.Hit{T: protocol.TypeHit, Target: protocol.HitCreature, ID: strconv.Itoa(c.ID), X: c.Pos.X, Y: c.Pos.Y, Amount: dmg}}}
	if c.HP > 0 {
		return append(events, d.creatureEvent(c))
	}
	c.HP = 1
	c.Resting = true
	c.Warn = nil
	events = append(events, notice(c.Owner, protocol.NoticeTired, c.Kind))
	if o := d.players[c.Owner]; o != nil && c.Mode == protocol.ModeFollow {
		return append(events, d.recall(o, c)...)
	}
	d.teleport(c, d.homeSpot(c))
	return append(events, d.creatureEvent(c))
}

// petsMorning heals and wakes captured creatures, in their card or out, and
// installed production creatures fed yesterday leave their product in
// their habitat.
func (d *Domain) petsMorning() []Event {
	var events []Event
	for _, c := range d.sortedCreatures() {
		if c.Owner == "" {
			continue
		}
		tm := d.cdef(c).Taming
		if b := d.buildings[c.Home]; b != nil && c.Mode == protocol.ModeHome && tm.Role == RoleProduction && c.Fed {
			n, stock := 1, tm.StockMax
			if o := d.players[c.Owner]; o != nil {
				n += d.extra(o.mod(ModProduction))
				stock += o.mod(ModStock)
				if o.mod(ModBoundSouls) > 0 {
					n = 0
				}
			}
			b.Ready = max(b.Ready, min(stock, b.Ready+n))
			events = append(events, d.buildingEvent(b))
		}
		c.Fed = false
		c.Resting = false
		c.HP = d.creatureMaxHP(c)
		events = append(events, d.creatureEvent(c))
	}
	for _, p := range d.sortedPlayers() {
		changed := false
		for _, card := range p.Cards {
			if card != nil && card.Out == "" {
				card.Fed, card.Resting = false, false
				card.HP = d.petMaxHP(p, card.Kind)
				changed = true
			}
		}
		if changed && p.Online {
			events = append(events, d.cardsEvent(p))
		}
	}
	return events
}

// collectProduce takes what a production creature left in its habitat.
func (d *Domain) collectProduce(p *Player, b *Building) Result {
	product := ""
	for _, cr := range d.content.Creatures {
		if cr.Taming != nil && cr.Taming.Habitat == b.Kind && cr.Taming.Product != "" {
			product = cr.Taming.Product
		}
	}
	if product == "" {
		return Result{Reason: ReasonNothing}
	}
	p.Bag[product] += b.Ready
	b.Ready = 0
	events := []Event{d.buildingEvent(b), d.bagEvent(p), notice(p.ID, protocol.NoticeProduce, product)}
	return Result{OK: true, Events: append(events, d.gainXP(p, XPProduce)...)}
}

// ---------- wild fauna ----------

// topUpFauna keeps the wild creatures of contenu.json's faune around, at the
// forest edge; nocturnal ones only at night.
func (d *Domain) topUpFauna() []Event {
	if !d.populated {
		return nil
	}
	var events []Event
	tiles := d.edgeTiles()
	for _, f := range d.content.Fauna {
		def := d.content.Creatures[f.Species]
		if def.Nocturnal && !d.night() {
			continue
		}
		have := 0
		for _, c := range d.creatures {
			if c.Kind == f.Species && c.Owner == "" && c.Fauna {
				have++
			}
		}
		for ; have < f.Count && len(tiles) > 0; have++ {
			i := d.rng.Intn(len(tiles))
			at := tiles[i]
			tiles = append(tiles[:i], tiles[i+1:]...)
			c, e := d.spawn(f.Species, at, false)
			c.Fauna = true
			events = append(events, e)
		}
	}
	return events
}

// faunaClock brings out the night creatures once night falls.
func (d *Domain) faunaClock() []Event {
	if !d.populated || !d.night() || d.faunaNight == d.Day() {
		return nil
	}
	d.faunaNight = d.Day()
	return d.topUpFauna()
}

func (d *Domain) occupiedByOther(c *Creature) bool {
	for _, o := range d.creatures {
		if o != c && o.Pos == c.Pos {
			return true
		}
	}
	return false
}

// hungerBack tells players when a creature that ate is hungry again.
func (d *Domain) hungerBack() []Event {
	var events []Event
	for _, c := range d.sortedCreatures() {
		if c.Owner != "" && c.ateAt > 0 && !c.hungerBack && d.hungry(c) {
			c.hungerBack = true
			events = append(events, d.creatureEvent(c))
		}
	}
	return events
}
