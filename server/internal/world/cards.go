package world

import (
	"sort"
	"time"

	"github.com/cdangeard/lostvalley/server/internal/protocol"
)

// Creature cards: where a player keeps the creatures they captured (see
// taming.go). A card's creature is either in the card, summoned at the
// player's side (only one at a time), or installed in its habitat. Cards
// belong to the player, not to the bag: they are kept on death.

// Card is one captured creature. While it is out of its card, the creature
// in the world holds its health and mood; they come back here on recall.
type Card struct {
	Kind    string
	HP      int
	Out     string // "", protocol.ModeFollow or protocol.ModeHome
	Home    int    // installed: its habitat's building ID
	Resting bool   // worn out: cannot be summoned before morning
	Fed     bool
	ateAt   float64
}

// cardSlots makes sure p has the number of slots the rules give.
func (d *Domain) cardSlots(p *Player) {
	for len(p.Cards) < d.content.Taming.Cards {
		p.Cards = append(p.Cards, nil)
	}
}

// freeCard is p's first empty slot, or -1.
func (d *Domain) freeCard(p *Player) int {
	d.cardSlots(p)
	for i, c := range p.Cards {
		if c == nil {
			return i
		}
	}
	return -1
}

// outCreature is the creature of p's card slot when it is out, or nil.
func (d *Domain) outCreature(p *Player, slot int) *Creature {
	for _, c := range d.sortedCreatures() {
		if c.Owner == p.ID && c.Card == slot {
			return c
		}
	}
	return nil
}

func (d *Domain) cardViews(p *Player) []protocol.CardView {
	d.cardSlots(p)
	out := make([]protocol.CardView, len(p.Cards))
	for i, card := range p.Cards {
		if card == nil {
			continue
		}
		v := protocol.CardView{Kind: card.Kind, HP: card.HP, MaxHP: d.content.Creatures[card.Kind].HP + p.mod(ModPetHP),
			Out: card.Out, Resting: card.Resting, Fed: card.Fed}
		if c := d.outCreature(p, i); c != nil {
			v.HP, v.Resting, v.Fed = c.HP, c.Resting, c.Fed
		}
		out[i] = v
	}
	return out
}

func (d *Domain) cardsEvent(p *Player) Event {
	return Event{To: p.ID, Msg: protocol.Cards{T: protocol.TypeCards, Cards: d.cardViews(p)}}
}

// Card summons, recalls or releases the creature of one of the player's cards.
func (d *Domain) Card(id string, slot int, op string, now time.Time) Result {
	p := d.players[id]
	if res, ok := d.ready(p, now); !ok {
		return res
	}
	d.cardSlots(p)
	if slot < 0 || slot >= len(p.Cards) || p.Cards[slot] == nil {
		return Result{Reason: ReasonNothing}
	}
	switch op {
	case protocol.CardSummon:
		res := d.summon(p, slot)
		if !res.OK {
			return res
		}
		return d.afterAction(p, 1, now, UseCooldown, res.Events)
	case protocol.CardRelease:
		return Result{OK: true, Events: d.release(p, slot)}
	}
	return Result{Reason: ReasonNothing}
}

// summon brings the creature of slot to p's side, sending back the one
// already out; summoning the one that is out sends it back.
func (d *Domain) summon(p *Player, slot int) Result {
	card := p.Cards[slot]
	cur := d.summoned(p)
	if cur != nil && cur.Card == slot {
		return Result{OK: true, Events: d.recall(p, cur)}
	}
	c := d.outCreature(p, slot) // installed in its habitat
	if (c != nil && c.Resting) || (c == nil && card.Resting) {
		return Result{Reason: ReasonTired}
	}
	var events []Event
	if cur != nil {
		events = d.recall(p, cur)
	}
	if c == nil {
		c, _ = d.spawn(card.Kind, p.Pos, false)
		c.Owner, c.Card, c.HP, c.Fed, c.ateAt = p.ID, slot, card.HP, card.Fed, card.ateAt
		c.Burrowed = false
		if c.HP <= 0 || c.HP > d.creatureMaxHP(c) {
			c.HP = d.creatureMaxHP(c)
		}
	}
	c.Mode, c.Home = protocol.ModeFollow, 0
	card.Out, card.Home = protocol.ModeFollow, 0
	c.readyAt = d.ct + 1
	d.teleport(c, behind(p))
	events = append(events, d.creatureEvent(c), d.cardsEvent(p), notice(p.ID, protocol.NoticeSummoned, c.Kind))
	return Result{OK: true, Events: events}
}

// recall sends a creature that is out back into its card.
func (d *Domain) recall(p *Player, c *Creature) []Event {
	d.cardSlots(p)
	card := p.Cards[c.Card]
	if card != nil {
		card.HP, card.Fed, card.Resting, card.ateAt = c.HP, c.Fed, c.Resting, c.ateAt
		card.Out, card.Home = "", 0
	}
	events := []Event{d.removeCreature(c, protocol.GoneRecalled)}
	if p.Online {
		events = append(events, d.cardsEvent(p), notice(p.ID, protocol.NoticeRecalled, c.Kind))
	}
	return events
}

// release sets the creature of slot free: it goes back to the wild, and the
// slot is empty again.
func (d *Domain) release(p *Player, slot int) []Event {
	card := p.Cards[slot]
	var events []Event
	if c := d.outCreature(p, slot); c != nil {
		events = append(events, d.removeCreature(c, protocol.GoneFled))
	}
	p.Cards[slot] = nil
	return append(events, d.cardsEvent(p), notice(p.ID, protocol.NoticeReleased, card.Kind))
}

// installAt is E on a habitat while p's summoned creature lives in that
// kind of building: it settles there. ok is false when it does not apply.
func (d *Domain) installAt(p *Player, b *Building) (Result, bool) {
	c := d.summoned(p)
	if c == nil || d.cdef(c).Taming.Habitat != b.Kind {
		return Result{}, false
	}
	if d.resident(b) != nil {
		return Result{OK: true, Events: []Event{notice(p.ID, protocol.NoticeHabitat, b.Kind)}}, true
	}
	c.Mode, c.Home = protocol.ModeHome, b.ID
	card := p.Cards[c.Card]
	card.Out, card.Home = protocol.ModeHome, b.ID
	d.teleport(c, d.homeSpot(c))
	return Result{OK: true, Events: []Event{d.creatureEvent(c), d.cardsEvent(p), notice(p.ID, protocol.NoticeHomed, c.Kind)}}, true
}

// cardCount is how many creatures the players of the domain have captured.
func (d *Domain) cardCount() int {
	n := 0
	for _, p := range d.players {
		for _, c := range p.Cards {
			if c != nil {
				n++
			}
		}
	}
	return n
}

// ---------- saving ----------

func (d *Domain) cardStates(p *Player) []CardState {
	if len(p.Cards) == 0 {
		return nil
	}
	out := make([]CardState, len(p.Cards))
	for i, card := range p.Cards {
		if card == nil {
			continue
		}
		cs := CardState{Kind: card.Kind, HP: card.HP, Out: card.Out, Home: card.Home, Resting: card.Resting, Fed: card.Fed}
		if c := d.outCreature(p, i); c != nil {
			cs.HP, cs.Resting, cs.Fed = c.HP, c.Resting, c.Fed
		}
		if cs.Out == protocol.ModeFollow {
			cs.Out = "" // back in its card when the player comes back
		}
		out[i] = cs
	}
	return out
}

// restoreCards gives p their saved cards and puts installed creatures back
// in their habitats.
func (d *Domain) restoreCards(p *Player, saved []CardState) {
	d.cardSlots(p)
	for i, cs := range saved {
		def, ok := d.content.Creatures[cs.Kind]
		if !ok || def.Taming == nil {
			continue
		}
		if i >= len(p.Cards) {
			i = d.freeCard(p)
			if i < 0 {
				break // fewer slots than before: the rest is lost
			}
		}
		card := &Card{Kind: cs.Kind, HP: cs.HP, Resting: cs.Resting, Fed: cs.Fed}
		p.Cards[i] = card
		if cs.Out == protocol.ModeHome {
			d.installSaved(p, i, cs.Home)
		}
	}
}

// installSaved puts the creature of a card back in its habitat, if the
// habitat still stands and nobody else took it.
func (d *Domain) installSaved(p *Player, slot, home int) {
	card := p.Cards[slot]
	tm := d.content.Creatures[card.Kind].Taming
	b := d.buildings[home]
	if b == nil || b.Kind != tm.Habitat || d.resident(b) != nil {
		return
	}
	c, _ := d.spawn(card.Kind, b.At, false)
	c.Owner, c.Card, c.Mode, c.Home = p.ID, slot, protocol.ModeHome, home
	c.Fed, c.Resting, c.Burrowed = card.Fed, card.Resting, false
	c.HP = card.HP
	if c.HP <= 0 || c.HP > d.creatureMaxHP(c) {
		c.HP = d.creatureMaxHP(c)
	}
	card.Out, card.Home = protocol.ModeHome, home
	d.teleport(c, d.homeSpot(c))
}

// restoreOldPets turns the tamed creatures of saves from before the cards
// into cards: production and guard creatures stay in their habitat.
func (d *Domain) restoreOldPets(states []PetState) {
	sort.SliceStable(states, func(i, j int) bool { return states[i].Owner < states[j].Owner })
	for _, ps := range states {
		p := d.players[ps.Owner]
		def, ok := d.content.Creatures[ps.Kind]
		if p == nil || !ok || def.Taming == nil {
			continue
		}
		slot := d.freeCard(p)
		if slot < 0 {
			continue
		}
		p.Cards[slot] = &Card{Kind: ps.Kind, HP: ps.HP, Fed: ps.Fed, Resting: ps.Resting}
		if def.Taming.Role != RoleCompanion && ps.Home > 0 {
			d.installSaved(p, slot, ps.Home)
		}
	}
}
