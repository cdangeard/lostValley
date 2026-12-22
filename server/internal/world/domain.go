// Package world holds the authoritative rules of a domain: who stands where,
// what can be walked on, what tools do, how crops grow and how time passes.
// It has no goroutines and no I/O, and takes the current time as an
// argument, so it is easy to test.
package world

import (
	"math/rand"
	"sort"
	"time"

	"github.com/cdangeard/lostvalley/server/internal/protocol"
)

// Point is a tile coordinate.
type Point struct{ X, Y int }

// Step returns p moved one tile in dir.
func (p Point) Step(dir string) Point {
	switch dir {
	case protocol.Up:
		return Point{p.X, p.Y - 1}
	case protocol.Down:
		return Point{p.X, p.Y + 1}
	case protocol.Left:
		return Point{p.X - 1, p.Y}
	case protocol.Right:
		return Point{p.X + 1, p.Y}
	}
	return p
}

// Minimum time between two actions of the same player. The client paces
// itself slightly slower, so honest clients never hit these.
const (
	MoveCooldown = 120 * time.Millisecond
	UseCooldown  = 250 * time.Millisecond
)

// Reasons an action is refused, sent back in protocol.Ack.
const (
	ReasonBlocked     = "blocked"
	ReasonTooFast     = "too_fast"
	ReasonNothing     = "nothing_there"
	ReasonBadDir      = "bad_direction"
	ReasonNotInDomain = "not_in_domain"
	ReasonWrongTool   = "wrong_tool" // e.g. the pickaxe on a tree
	ReasonExhausted   = "exhausted"  // not enough energy left
	ReasonEmptyCan    = "empty_can"  // the watering can needs refilling
	ReasonNoItem      = "no_item"    // the player does not carry that item
	ReasonAsleep      = "asleep"     // in bed: move to get up first
	ReasonNotNow      = "not_now"    // e.g. going to bed with a creature close by
)

// Player is a character in the domain.
type Player struct {
	ID       string
	Name     string
	Pos      Point
	Facing   string
	Tools    []string       // equipped: kept on death
	Bag      map[string]int // lost on death
	Energy   int
	HP       int
	Water    int // in the watering can
	Online   bool
	Sleeping bool
	Level    int             // 1 at the start
	XP       int             // total experience
	Talents  map[string]bool // nodes of the constellation taken, besides the heart
	mods     map[string]int  // what the talents add up to
	Cards    []*Card         // captured creatures (nil: empty slot): kept on death
	Meal     string          // the dish eaten today: its bonus lasts until morning
	mealMods map[string]int  // that dish's bonus
	readyAt  time.Time
	turnAt   int               // combat tick of this player's next turn while au pas
	turn     protocol.TurnView // last combat state sent to the player
	explored []bool            // tiles of mist the player has seen through
}

func (p *Player) view() protocol.PlayerView {
	return protocol.PlayerView{ID: p.ID, Name: p.Name, X: p.Pos.X, Y: p.Pos.Y, Facing: p.Facing, Sleeping: p.Sleeping, HP: p.HP}
}

func (p *Player) bagCopy() map[string]int {
	out := make(map[string]int, len(p.Bag))
	for k, v := range p.Bag {
		if v > 0 {
			out[k] = v
		}
	}
	return out
}

func (p *Player) hasTool(name string) bool {
	for _, t := range p.Tools {
		if t == name {
			return true
		}
	}
	return false
}

// Event is a message to deliver after an action. To is a player ID, or empty
// for everyone online in the domain.
type Event struct {
	To  string
	Msg any
}

// Result is the outcome of a player action.
type Result struct {
	OK     bool
	Reason string
	Events []Event
}

// Domain is one valley instance and everything in it.
type Domain struct {
	Map          *Map
	content      *Content
	rng          *rand.Rand
	players      map[string]*Player
	resources    []*ResourceNode
	resAt        map[Point]*ResourceNode
	nextWildID   int // next ID for a node the valley grows by itself
	natureMinute int // last game minute nature was checked
	plots        map[Point]*Plot

	claim          []bool // tiles that belong to the domain: building is allowed there
	buildings      map[int]*Building
	bAt            map[Point]*Building
	nextBuildingID int
	chest          map[string]int       // the house chest, safe from death
	villagers      map[string]*Villager // those who settled in the valley

	creatures      map[int]*Creature
	nextCreatureID int
	ct             int       // combat clock, in ticks
	rtNext         time.Time // when the combat clock next ticks in real time
	waitSince      time.Time // when the players au pas started waiting on each other
	pendingSleep   bool      // someone fell: check whether the night passes
	lastWaveDay    int
	faunaNight     int // last day the night creatures came out
	populated      bool

	minutes   float64   // game minutes since midnight before day 1
	weather   string    // today's weather
	lastTick  time.Time // real time the clock was last advanced to
	mornings  int       // mornings run since this Domain was created
	clockStep int       // last half-hour announced to clients

	lastAct *mimicAct // what the player's current action did, for their creature to copy
}

// NewDomain places the map's resources and returns an empty domain whose
// clock stands at the first morning. seed drives weather and mutations.
func NewDomain(m *Map, c *Content, seed int64) *Domain {
	d := &Domain{
		Map: m, content: c, rng: rand.New(rand.NewSource(seed)),
		players: map[string]*Player{}, resAt: map[Point]*ResourceNode{}, plots: map[Point]*Plot{},
		buildings: map[int]*Building{}, bAt: map[Point]*Building{}, chest: map[string]int{},
		creatures: map[int]*Creature{}, villagers: map[string]*Villager{},
		minutes: float64(c.Time.WakeHour * 60), weather: protocol.WeatherSun,
	}
	d.initClaim()
	d.nextWildID = FirstWildID
	for i, s := range m.Resources {
		if _, taken := d.resAt[s.At]; taken || c.Nature[s.Kind] == nil {
			continue // two objects on one tile: keep the first; unknown kinds are left out
		}
		id := s.ID
		if id <= 0 {
			id = i + 1
		}
		stage := c.Nature[s.Kind].Mature()
		if s.Stage >= 0 && s.Stage < stage {
			stage = s.Stage
		}
		d.addNode(d.newNode(id, s.Kind, s.At, stage))
	}
	d.clockStep = d.halfHour()
	return d
}

// Player returns a player by ID, or nil.
func (d *Domain) Player(id string) *Player { return d.players[id] }

// Mornings counts the days that have ended since the domain was created or
// restored. The instance saves when it changes.
func (d *Domain) Mornings() int { return d.mornings }

func (d *Domain) newPlayer(id string) *Player {
	p := &Player{ID: id, Pos: d.Map.Spawn, Facing: protocol.Down,
		Tools: append([]string(nil), d.content.StarterTools...), Bag: map[string]int{},
		Energy: d.content.Energy.Max, HP: d.content.Health.Max, Water: d.content.WateringCanSize,
		Level: 1, Talents: map[string]bool{}, mods: map[string]int{}}
	d.cardSlots(p)
	for k, v := range d.content.StarterBag {
		p.Bag[k] = v
	}
	return p
}

// Join brings a player online, creating the character on first visit.
// A returning player keeps their position, tools and bag.
func (d *Domain) Join(id, name string, now time.Time) []Event {
	events := d.advanceClock(now) // time so far ran at the pace of who was here
	p := d.players[id]
	if p == nil {
		p = d.newPlayer(id)
		d.players[id] = p
	}
	if name != "" {
		p.Name = name
	}
	if !d.Walkable(p.Pos) {
		p.Pos = d.Map.Spawn // the map changed under a saved player
	}
	if p.HP <= 0 {
		p.HP = d.maxHP(p)
	}
	p.Online = true
	p.Sleeping = false
	d.explore(p)
	p.turn = protocol.TurnView{}
	p.turnAt = d.ct
	events = append(events, d.playerEvent(p))
	if !d.populated {
		d.populated = true
		events = append(events, d.topUpEdge()...)
		events = append(events, d.topUpFauna()...)
	}
	return append(events, d.turnEvents()...)
}

// Leave takes a player offline. Their character stays in the domain.
func (d *Domain) Leave(id string, now time.Time) []Event {
	p := d.players[id]
	if p == nil || !p.Online {
		return nil
	}
	events := d.advanceClock(now)
	if d.awake(p) && d.threatened(p) {
		// Closing the game with a creature at your throat counts as falling.
		events = append(events, d.knockOut(p)...)
		d.pendingSleep = false
	}
	if c := d.summoned(p); c != nil {
		events = append(events, d.recall(p, c)...)
	}
	p.Online = false
	p.Sleeping = false
	events = append(events, Event{Msg: protocol.PlayerLeft{T: protocol.TypePlayerLeft, ID: id}})
	if d.everyoneAsleep() {
		events = append(events, d.sleepThrough(now)...)
	}
	return events
}

// Welcome builds the full state sent to a player who just joined.
func (d *Domain) Welcome(id, mapName string) protocol.Welcome {
	w := protocol.Welcome{T: protocol.TypeWelcome, Version: protocol.Version, You: id, Map: mapName,
		Players: []protocol.PlayerView{}, Resources: make([]protocol.ResourceView, 0, len(d.resources)),
		Plots: d.plotViews(), Clock: d.ClockView(), Tools: []string{}, Inventory: map[string]int{},
		Creatures: d.creatureViews(), Buildings: d.buildingViews(), Claim: d.claimString(),
		Villagers: d.villagerViews(), Bonds: d.bondViews(id)}
	for _, p := range d.sortedPlayers() {
		if p.Online {
			w.Players = append(w.Players, p.view())
		}
	}
	for _, r := range d.resources {
		if !r.Removed {
			w.Resources = append(w.Resources, resourceView(r))
		}
	}
	if p := d.players[id]; p != nil {
		w.Tools = append(w.Tools, p.Tools...)
		w.Inventory = p.bagCopy()
		w.Stats = d.stats(p)
		w.Turn = d.turnView(p)
		w.Progress = d.progressView(p)
		w.Cards = d.cardViews(p)
		w.Explored = encodeExplored(p.explored)
	}
	return w
}

func (d *Domain) stats(p *Player) protocol.StatsView {
	return protocol.StatsView{HP: p.HP, MaxHP: d.maxHP(p), Energy: p.Energy, MaxEnergy: d.maxEnergy(p),
		Water: p.Water, WaterMax: d.canSize(p), Meal: p.Meal}
}

func (d *Domain) statsEvent(p *Player) Event {
	return Event{To: p.ID, Msg: protocol.Stats{T: protocol.TypeStats, Stats: d.stats(p)}}
}

func (d *Domain) playerEvent(p *Player) Event {
	return Event{Msg: protocol.Player{T: protocol.TypePlayer, Player: p.view()}}
}

// Walkable reports whether a player may stand on p. Plots never block;
// buildings and creatures do.
func (d *Domain) Walkable(p Point) bool {
	if d.Map.Blocked(p) || d.bAt[p] != nil || d.creatureAt(p) != nil || d.villagerAt(p) != nil {
		return false
	}
	if r := d.resAt[p]; r != nil && r.blocks() {
		return false
	}
	return true
}

// Move steps the player one tile. Into an obstacle, the player only turns.
// A sleeping player gets out of bed.
func (d *Domain) Move(id, dir string, now time.Time) Result {
	p := d.players[id]
	if p == nil || !p.Online {
		return Result{Reason: ReasonNotInDomain}
	}
	if !protocol.ValidDir(dir) {
		return Result{Reason: ReasonBadDir}
	}
	if now.Before(p.readyAt) {
		return Result{Reason: ReasonTooFast}
	}
	if p.Sleeping {
		// Getting out of bed takes no turn.
		p.Sleeping = false
		p.Facing = dir
		p.readyAt = now.Add(MoveCooldown)
		p.turnAt = d.ct
		return Result{OK: true, Events: append([]Event{d.playerEvent(p)}, d.runCombat(now)...)}
	}
	if d.engaged(p) && p.turnAt > d.ct {
		return Result{Reason: ReasonNotYourTurn}
	}
	target := p.Pos.Step(dir)
	if pet := d.creatureAt(target); pet != nil && d.swapWithPet(p, pet) {
		p.Facing = dir
		events := append([]Event{d.playerEvent(p), d.creatureEvent(pet)}, d.tamingWalk(p)...)
		return d.afterAction(p, d.content.Combat.MoveTicks, now, MoveCooldown, events)
	}
	if !d.Walkable(target) {
		// Turning to face something is free, even au pas.
		res := Result{Reason: ReasonBlocked}
		if p.Facing != dir {
			p.Facing = dir
			res.Events = []Event{d.playerEvent(p)}
		}
		return res
	}
	p.Facing = dir
	p.Pos = target
	d.explore(p)
	events := []Event{d.playerEvent(p)}
	if !d.engaged(p) {
		events = append(events, d.petsTrail(p)...)
	} else {
		events = append(events, d.tamingWalk(p)...)
	}
	return d.afterAction(p, d.content.Combat.MoveTicks, now, MoveCooldown, events)
}

// FaceCooldown is how soon a player may act again after turning in place:
// short, so a tap to turn then a step feels immediate.
const FaceCooldown = 60 * time.Millisecond

// Face turns the player toward dir without leaving the tile. It costs no
// tick, even au pas, like turning against a wall. Turning gets a sleeping
// player out of bed.
func (d *Domain) Face(id, dir string, now time.Time) Result {
	p := d.players[id]
	if p == nil || !p.Online {
		return Result{Reason: ReasonNotInDomain}
	}
	if !protocol.ValidDir(dir) {
		return Result{Reason: ReasonBadDir}
	}
	if now.Before(p.readyAt) {
		return Result{Reason: ReasonTooFast}
	}
	if p.Facing == dir && !p.Sleeping {
		return Result{OK: true}
	}
	p.Facing = dir
	p.readyAt = now.Add(FaceCooldown)
	if p.Sleeping {
		// Out of bed, as with a step: the player's turn starts now.
		p.Sleeping = false
		p.turnAt = d.ct
		return Result{OK: true, Events: append([]Event{d.playerEvent(p)}, d.runCombat(now)...)}
	}
	return Result{OK: true, Events: []Event{d.playerEvent(p)}}
}

// Use acts on the tile in front of the player with item (see protocol.Use).
func (d *Domain) Use(id, item string, now time.Time) Result {
	p := d.players[id]
	if res, ok := d.ready(p, now); !ok {
		return res
	}
	d.lastAct = nil
	res := d.use(p, item, now)
	if !res.OK {
		return res
	}
	if a := d.lastAct; a != nil {
		d.lastAct = nil
		res.Events = append(res.Events, d.mimic(p, *a)...)
	}
	ticks := 1
	if p.hasTool(item) {
		ticks = d.toolTicks(item)
	}
	return d.afterAction(p, ticks, now, UseCooldown, res.Events)
}

func (d *Domain) use(p *Player, item string, now time.Time) Result {
	front := p.Pos.Step(p.Facing)

	// A weapon swung at a creature fights before anything else.
	if p.hasTool(item) {
		if events, hit := d.attack(p, item); hit {
			return Result{OK: true, Events: events}
		}
	}
	// A villager in front: a chat, or a gift from the bag.
	if v := d.villagerAt(front); v != nil {
		return d.useOnVillager(p, v, item)
	}
	// A creature in front: feed it, or tell a tamed one to follow or stay.
	if c := d.creatureAt(front); c != nil {
		if res, ok := d.useOnCreature(p, c, item); ok {
			return res
		}
	}
	// A dish is eaten whatever the player faces, but the pot opens its recipes.
	if b := d.bAt[front]; p.Bag[item] > 0 && d.isDish(item) && (b == nil || b.Kind != BuildingPot) {
		events, reason := d.eatDish(p, item)
		if reason != "" {
			return Result{Reason: reason}
		}
		return Result{OK: true, Events: events}
	}
	// Food is eaten whatever the player faces, as long as it does some good.
	if p.Bag[item] > 0 && d.content.Food[item] > 0 && p.HP < d.maxHP(p) {
		events, reason := d.eatFood(p, item)
		if reason != "" {
			return Result{Reason: reason}
		}
		return Result{OK: true, Events: events}
	}
	// Whatever is in hand, the bed, the chest, buildings and ripe crops answer first.
	if d.Map.HasBed && front == d.Map.Bed {
		if d.engaged(p) {
			return Result{Reason: ReasonNotNow} // no sleeping with a creature around
		}
		return d.goToBed(p, now)
	}
	if d.Map.HasChest && front == d.Map.Chest {
		return Result{OK: true, Events: []Event{d.chestEvent(p, true)}}
	}
	if b := d.bAt[front]; b != nil {
		if res, ok := d.installAt(p, b); ok {
			return res
		}
		if res, ok := d.useBuilding(p, b, item, now); ok {
			return res
		}
	}
	if plot := d.plots[front]; plot != nil && d.ripe(plot) {
		d.did(MimicHarvest, front, "")
		return Result{OK: true, Events: d.harvest(p, plot)}
	}
	// Berries, mushrooms and flowers are picked by hand, whatever is held.
	if r := d.resAt[front]; r != nil && r.Mature() && r.def.Picked() && !r.canClear(item) {
		return Result{OK: true, Events: d.pick(p, r)}
	}
	// An old standing stone tells a little of the valley's past.
	if text, ok := d.Map.Steles[front]; ok {
		return Result{OK: true, Events: []Event{{To: p.ID, Msg: protocol.Notice{T: protocol.TypeNotice, Code: protocol.NoticeLore, Arg: text}}}}
	}

	switch {
	case item == "":
		return Result{Reason: ReasonNothing}
	case p.hasTool(item):
		return d.useTool(p, item, front, now)
	case p.Bag[item] > 0 && d.content.CropForSeed(item) != "":
		return d.sow(p, item, front, now)
	case p.Bag[item] > 0 && d.content.Food[item] > 0:
		events, reason := d.eatFood(p, item)
		if reason != "" {
			return Result{Reason: reason}
		}
		return Result{OK: true, Events: events}
	default:
		return Result{Reason: ReasonNoItem}
	}
}

func (d *Domain) goToBed(p *Player, now time.Time) Result {
	p.Sleeping = true
	events := []Event{{Msg: protocol.Player{T: protocol.TypePlayer, Player: p.view()}}}
	if d.everyoneAsleep() {
		events = append(events, d.sleepThrough(now)...)
	} else {
		events = append(events, Event{To: p.ID, Msg: protocol.Notice{T: protocol.TypeNotice, Code: protocol.NoticeWaiting}})
	}
	return Result{OK: true, Events: events}
}

func (d *Domain) useTool(p *Player, tool string, front Point, now time.Time) Result {
	cost := d.content.Tools[tool].Energy
	spend := func() []Event { return d.spendEnergy(p, cost) }
	// Refilling the can is free; everything else needs the energy for it.
	if tool == "arrosoir" && d.Map.Water(front) {
		p.Water = d.canSize(p)
		return Result{OK: true, Events: []Event{d.statsEvent(p)}}
	}

	r := d.resAt[front]
	plot := d.plots[front]
	if r != nil && r.Depleted && r.def.Stump && tool == "pioche" {
		// Digging out a stump with the pickaxe clears the land for good.
		if !d.canSpend(p, cost) {
			return Result{Reason: ReasonExhausted}
		}
		return Result{OK: true, Events: append(spend(), d.uproot(p, r)...)}
	}
	if r != nil && r.canClear(tool) {
		// A seedling, a young tree or a bare bush comes out whole.
		if !d.canSpend(p, cost) {
			return Result{Reason: ReasonExhausted}
		}
		return Result{OK: true, Events: append(spend(), d.clearNode(p, r, tool)...)}
	}
	if r != nil && !r.Depleted && r.blocks() {
		if !r.Mature() || r.def.Tool != tool {
			return Result{Reason: ReasonWrongTool}
		}
		if !d.canSpend(p, cost) {
			return Result{Reason: ReasonExhausted}
		}
		d.did(strikeAction(tool), front, "")
		return Result{OK: true, Events: append(spend(), d.strike(p, r, now)...)}
	}
	if r != nil && r.Mature() && r.def.Tool == tool {
		// Something low that can be walked over, like mushrooms cut with the scythe.
		if !d.canSpend(p, cost) {
			return Result{Reason: ReasonExhausted}
		}
		d.did(strikeAction(tool), front, "")
		return Result{OK: true, Events: append(spend(), d.strike(p, r, now)...)}
	}

	switch tool {
	case "houe":
		if !d.canTill(front) {
			return Result{Reason: ReasonNothing}
		}
		if !d.canSpend(p, cost) {
			return Result{Reason: ReasonExhausted}
		}
		np := &Plot{At: front, State: protocol.PlotTilled}
		d.plots[front] = np
		d.did(MimicTill, front, "")
		events := append(spend(), d.plotEvent(np))
		return Result{OK: true, Events: append(events, d.gainXP(p, XPTill)...)}

	case "arrosoir":
		if plot == nil || plot.Watered || (plot.State != protocol.PlotTilled && plot.State != protocol.PlotCrop) {
			return Result{Reason: ReasonNothing}
		}
		if p.mod(ModGreenThumb) > 0 {
			return Result{Reason: ReasonGreenThumb}
		}
		if p.Water <= 0 {
			return Result{Reason: ReasonEmptyCan}
		}
		if !d.canSpend(p, cost) {
			return Result{Reason: ReasonExhausted}
		}
		p.Water--
		plot.Watered = true
		d.did(MimicWater, front, "")
		events := append(spend(), d.plotEvent(plot))
		events = append(events, d.waterBeside(p, front)...)
		return Result{OK: true, Events: append(events, d.gainXP(p, XPWater)...)}

	case "faux":
		if plot == nil || (plot.State != protocol.PlotWild && plot.State != protocol.PlotWithered) {
			return Result{Reason: ReasonNothing}
		}
		if !d.canSpend(p, cost) {
			return Result{Reason: ReasonExhausted}
		}
		d.did(MimicMow, front, "")
		return Result{OK: true, Events: append(spend(), d.mowPlot(p, plot)...)}
	}
	return Result{Reason: ReasonNothing}
}

// waterBeside is Pluie fine: the can may spill over the two plots beside.
func (d *Domain) waterBeside(p *Player, at Point) []Event {
	if !d.chance(p.mod(ModWideCan)) {
		return nil
	}
	var events []Event
	l, r := sideDirs(p.Facing)
	for _, dir := range []string{l, r} {
		plot := d.plots[at.Step(dir)]
		if plot == nil || plot.Watered || (plot.State != protocol.PlotTilled && plot.State != protocol.PlotCrop) {
			continue
		}
		plot.Watered = true
		events = append(events, d.plotEvent(plot))
	}
	return events
}

func (d *Domain) canTill(at Point) bool {
	if !d.Map.Cultivable(at) || d.resAt[at] != nil || d.plots[at] != nil || d.bAt[at] != nil {
		return false
	}
	return !d.occupied(at) && d.creatureAt(at) == nil
}

func (d *Domain) sow(p *Player, seed string, front Point, now time.Time) Result {
	plot := d.plots[front]
	if plot == nil || plot.State != protocol.PlotTilled {
		return Result{Reason: ReasonNothing}
	}
	p.Bag[seed]--
	d.did(MimicSow, front, seed)
	plot.State = protocol.PlotCrop
	plot.Crop = d.content.CropForSeed(seed)
	plot.Growth = 0
	plot.Neglect = 0
	plot.Sower = p.ID
	plot.DryDays = 0
	events := []Event{d.plotEvent(plot), d.bagEvent(p)}
	return Result{OK: true, Events: append(events, d.gainXP(p, XPSow)...)}
}

func (d *Domain) harvest(p *Player, plot *Plot) []Event {
	def := d.crop(plot)
	amount := def.Amount
	if sower := d.players[plot.Sower]; sower != nil && sower.mod(ModGreenThumb) > 0 {
		amount *= 2 // grown the green-thumb way: twice as big
	}
	wildGarden := p.mod(ModWildGarden) > 0
	if wildGarden && def.Wild {
		amount *= 2
	}
	plain := wildGarden && !def.Wild // Jardin sauvage: ordinary crops give their share and nothing else
	if !plain {
		amount += d.extra(p.mod(ModYield))
	}
	p.Bag[def.Harvest] += amount
	if !plain && ((def.SeedChance > 0 && d.rng.Float64() < def.SeedChance) || d.chance(p.mod(ModSeedBack))) {
		p.Bag[def.Seed]++
	}
	if def.Regrow > 0 {
		// Fruit: the plant stays and bears again.
		plot.Growth, plot.Neglect, plot.DryDays = def.Days-def.Regrow, 0, 0
	} else {
		plot.State, plot.Crop, plot.Growth, plot.Neglect, plot.Sower = protocol.PlotTilled, "", 0, 0, ""
	}
	return append([]Event{d.plotEvent(plot), d.bagEvent(p)}, d.gainXP(p, XPHarvest)...)
}

// mowYield is what cutting weeds or tall grass gives: fibre, sometimes a seed.
func (d *Domain) mowYield(p *Player) []Event {
	p.Bag["fibre"]++
	m := d.content.Mowing
	if len(m.Seeds) > 0 && d.rng.Float64() < m.SeedChance {
		p.Bag[m.Seeds[d.rng.Intn(len(m.Seeds))]]++
	}
	if len(m.Seeds) > 0 && d.chance(p.mod(ModMowSeed)) {
		p.Bag[m.Seeds[d.rng.Intn(len(m.Seeds))]]++
	}
	if m.OblivionRate > 0 && d.rng.Float64() < m.OblivionRate+float64(p.mod(ModMowOblivion))/100 {
		p.Bag[OblivionSeed]++
	}
	return []Event{d.bagEvent(p)}
}

// strike hits a resource node with the right tool. When its last hit lands,
// the drop goes into the player's bag and the node starts regrowing.
func (d *Domain) strike(p *Player, r *ResourceNode, now time.Time) []Event {
	r.Hits--
	if r.Hits > 0 && d.chance(p.mod(ModDoubleStrike)) {
		r.Hits--
	}
	var events []Event
	if r.Hits <= 0 {
		def := r.def
		r.Hits = 0
		if def.Vanishes {
			r.Removed = true
			delete(d.resAt, r.At)
		} else {
			r.Depleted = true
			d.schedule(r, d.minutes)
			d.quicken(p, r)
		}
		if def.Tool == "faux" && def.Item == "fibre" {
			p.Bag["fibre"] += def.Amount - 1
			events = append(events, d.mowYield(p)...) // fibre, and sometimes a seed
		} else {
			amount := def.Amount + d.extra(p.mod(ModMaterials))
			if p.mod(ModForestPact) > 0 {
				amount = max(1, amount-1)
			}
			p.Bag[def.Item] += amount
			events = append(events, d.bagEvent(p))
		}
		events = append(events, d.gainXP(p, XPResource)...)
	}
	return append(events, Event{Msg: resourceMsg(r)})
}

func (d *Domain) bagEvent(p *Player) Event {
	return Event{To: p.ID, Msg: protocol.Inventory{T: protocol.TypeInventory, Items: p.bagCopy()}}
}

// Tick moves the clock to now (running any mornings on the way), regrows
// resources whose time has come, and tells clients the time now and then.
func (d *Domain) Tick(now time.Time) []Event {
	events := d.advanceClock(now)
	if m := int(d.minutes); m != d.natureMinute {
		d.natureMinute = m
		events = append(events, d.growNature()...)
	}
	if step := d.halfHour(); step != d.clockStep {
		d.clockStep = step
		events = append(events, d.clockEvent())
		events = append(events, d.wanderVillagers()...)
	}
	events = append(events, d.faunaClock()...)
	events = append(events, d.hungerBack()...)
	if wave := d.maybeWave(); len(wave) > 0 {
		events = append(events, wave...)
		events = append(events, d.turnEvents()...)
	}
	return append(events, d.tickCombat(now)...)
}

func (d *Domain) halfHour() int { return int(d.minutes / 30) }

func (d *Domain) occupied(at Point) bool {
	for _, p := range d.players {
		if p.Online && p.Pos == at {
			return true
		}
	}
	return false
}

func (d *Domain) sortedPlayers() []*Player {
	out := make([]*Player, 0, len(d.players))
	for _, p := range d.players {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func resourceView(r *ResourceNode) protocol.ResourceView {
	return protocol.ResourceView{ID: r.ID, Kind: r.Kind, X: r.At.X, Y: r.At.Y, Hits: r.Hits, Stage: r.Stage,
		Depleted: r.Depleted, Removed: r.Removed}
}

func resourceMsg(r *ResourceNode) protocol.Resource {
	return protocol.Resource{T: protocol.TypeResource, Resource: resourceView(r)}
}
