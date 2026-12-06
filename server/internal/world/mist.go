package world

import "encoding/base64"

// The Bois des Brumes. In the mist a player sees only a few tiles around
// them (MistRules.Sight, more with the vueBrume bonus); what they have seen
// stays explored, and the client lifts the mist there for good. Creatures
// see less far too when they or their prey stand in the mist.
//
// The client marks explored tiles with the same rule as explore, so only the
// saved state travels, once, in Welcome.

// mistSight is how far p sees in the mist.
func (d *Domain) mistSight(p *Player) int {
	return max(1, d.content.Mist.Sight+p.mod(ModMistSight))
}

// explore marks the mist tiles p sees from where they stand: those whose
// centre lies within mistSight tiles.
func (d *Domain) explore(p *Player) {
	m := d.Map
	if len(m.mist) == 0 {
		return
	}
	if len(p.explored) != m.Width*m.Height {
		p.explored = make([]bool, m.Width*m.Height)
	}
	r := d.mistSight(p)
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			if dx*dx+dy*dy > r*r {
				continue
			}
			t := Point{p.Pos.X + dx, p.Pos.Y + dy}
			if m.Mist(t) {
				p.explored[t.Y*m.Width+t.X] = true
			}
		}
	}
}

// Explored reports whether p has seen the mist tile t.
func (p *Player) Explored(m *Map, t Point) bool {
	return m.InBounds(t) && len(p.explored) == m.Width*m.Height && p.explored[t.Y*m.Width+t.X]
}

// encodeExplored packs explored tiles in base64, one bit per tile.
func encodeExplored(e []bool) string {
	any := false
	b := make([]byte, (len(e)+7)/8)
	for i, on := range e {
		if on {
			b[i/8] |= 1 << (i % 8)
			any = true
		}
	}
	if !any {
		return ""
	}
	return base64.StdEncoding.EncodeToString(b)
}

// decodeExplored reads what encodeExplored wrote; a save for a map of
// another size is dropped.
func (d *Domain) decodeExplored(s string) []bool {
	n := d.Map.Width * d.Map.Height
	b, err := base64.StdEncoding.DecodeString(s)
	if s == "" || err != nil || len(b) != (n+7)/8 {
		return nil
	}
	e := make([]bool, n)
	for i := range e {
		e[i] = b[i/8]&(1<<(i%8)) != 0 && d.Map.mist[i]
	}
	return e
}

// inMist reports whether creature sight is cut short between a and b.
func (d *Domain) inMist(a, b Point) bool {
	return d.Map.Mist(a) || d.Map.Mist(b)
}
