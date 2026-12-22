package main

import (
	"image"
	"image/color"
	"math"
)

// A paint is a small sprite built from shaded shapes, the way a pixel artist
// blocks one in: every shape has a colour ramp (dark to light, cool shadows
// to warm lights), is lit from the upper left, and throws a contact shadow on
// what it covers. finish() then snaps the light to the ramp's flat bands and
// draws a coloured outline, darker on the shaded side.
type paint struct {
	w, h  int
	ramp  [][]color.RGBA
	lvl   []float64
	set   []bool
	fixed []bool
	col   []color.RGBA
	over  []dot
}

type dot struct {
	x, y int
	c    color.RGBA
}

func newPaint(w, h int) *paint {
	n := w * h
	return &paint{w: w, h: h, ramp: make([][]color.RGBA, n), lvl: make([]float64, n),
		set: make([]bool, n), fixed: make([]bool, n), col: make([]color.RGBA, n)}
}

func (p *paint) in(x, y int) bool { return x >= 0 && y >= 0 && x < p.w && y < p.h }

// shape fills the pixels where f says so, with the light it returns (0..1).
func (p *paint) shape(ramp []color.RGBA, f func(x, y float64) (float64, bool)) {
	mask := make([]bool, p.w*p.h)
	for y := 0; y < p.h; y++ {
		for x := 0; x < p.w; x++ {
			v, ok := f(float64(x)+0.5, float64(y)+0.5)
			if !ok {
				continue
			}
			i := y*p.w + x
			mask[i], p.set[i], p.fixed[i] = true, true, false
			p.ramp[i], p.lvl[i] = ramp, v
		}
	}
	for y := 0; y < p.h-1; y++ {
		for x := 0; x < p.w; x++ {
			if below := (y+1)*p.w + x; mask[y*p.w+x] && !mask[below] && p.set[below] {
				p.lvl[below] -= 0.24
			}
		}
	}
}

// lit is the light on a round surface whose normal leans (nx, ny) on screen.
func lit(nx, ny float64) float64 {
	nz := math.Sqrt(math.Max(0, 1-nx*nx-ny*ny))
	return 0.42 + 0.58*(-0.42*nx-0.68*ny+0.6*nz)
}

func (p *paint) ellipse(cx, cy, rx, ry float64, ramp []color.RGBA) {
	p.shape(ramp, func(x, y float64) (float64, bool) {
		nx, ny := (x-cx)/rx, (y-cy)/ry
		return lit(nx, ny), nx*nx+ny*ny <= 1
	})
}

// limb is a capsule from (x0, y0) to (x1, y1), its radius going from r0 to r1.
func (p *paint) limb(x0, y0, r0, x1, y1, r1 float64, ramp []color.RGBA) {
	dx, dy := x1-x0, y1-y0
	l2 := math.Max(1e-6, dx*dx+dy*dy)
	p.shape(ramp, func(x, y float64) (float64, bool) {
		t := max(0, min(1, ((x-x0)*dx+(y-y0)*dy)/l2))
		r := r0 + (r1-r0)*t
		nx, ny := (x-x0-dx*t)/r, (y-y0-dy*t)/r
		return lit(nx, ny), nx*nx+ny*ny <= 1
	})
}

// box is a flat face, lit at v at its top and v-fall at its foot.
func (p *paint) box(x0, y0, w, h, v, fall float64, ramp []color.RGBA) {
	p.shape(ramp, func(x, y float64) (float64, bool) {
		if x < x0 || y < y0 || x >= x0+w || y >= y0+h {
			return 0, false
		}
		return v - fall*(y-y0)/h, true
	})
}

// poly is a flat convex or concave face with an even light.
func (p *paint) poly(ramp []color.RGBA, v float64, pts ...[2]float64) {
	p.shape(ramp, func(x, y float64) (float64, bool) {
		in := false
		for i, j := 0, len(pts)-1; i < len(pts); j, i = i, i+1 {
			a, b := pts[i], pts[j]
			if (a[1] > y) != (b[1] > y) && x < (b[0]-a[0])*(y-a[1])/(b[1]-a[1])+a[0] {
				in = !in
			}
		}
		return v, in
	})
}

// shift brightens or darkens what is already there, where f says so.
func (p *paint) shift(f func(x, y int) float64) {
	for y := 0; y < p.h; y++ {
		for x := 0; x < p.w; x++ {
			if p.set[y*p.w+x] {
				p.lvl[y*p.w+x] += f(x, y)
			}
		}
	}
}

// dot sets one pixel of the body, inside the outline.
func (p *paint) dot(x, y int, c color.RGBA) {
	if p.in(x, y) {
		i := y*p.w + x
		p.set[i], p.fixed[i], p.col[i] = true, true, c
	}
}

func (p *paint) bar(x0, y0, w, h int, c color.RGBA) {
	for y := y0; y < y0+h; y++ {
		for x := x0; x < x0+w; x++ {
			p.dot(x, y, c)
		}
	}
}

// top sets a pixel drawn over everything, outline included.
func (p *paint) top(x, y int, c color.RGBA) { p.over = append(p.over, dot{x, y, c}) }

// ink is the outline colour next to a colour: darker and cooler.
func ink(c color.RGBA, f float64) color.RGBA {
	return color.RGBA{uint8(float64(c.R) * f), uint8(float64(c.G) * f * 0.98), uint8(min(255, float64(c.B)*f*1.12+6)), 255}
}

// finish renders the sprite. outline 0 leaves the edges bare.
func (p *paint) finish(outline float64) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, p.w, p.h))
	put := func(x, y int, c color.RGBA) {
		if p.in(x, y) {
			img.SetNRGBA(x, y, color.NRGBA(c))
		}
	}
	at := func(x, y int) (color.RGBA, bool) {
		if !p.in(x, y) || !p.set[y*p.w+x] {
			return color.RGBA{}, false
		}
		i := y*p.w + x
		if p.fixed[i] {
			return p.col[i], true
		}
		r := p.ramp[i]
		return r[max(0, min(len(r)-1, int(math.Floor(p.lvl[i]*float64(len(r))))))], true
	}
	for y := 0; y < p.h; y++ {
		for x := 0; x < p.w; x++ {
			if c, ok := at(x, y); ok {
				put(x, y, c)
				continue
			}
			if outline == 0 {
				continue
			}
			base := func(x, y int) (color.RGBA, bool) { // the darkest colour of a neighbour
				c, ok := at(x, y)
				if ok && !p.fixed[y*p.w+x] {
					c = p.ramp[y*p.w+x][0]
				}
				return c, ok
			}
			if c, ok := base(x, y-1); ok {
				put(x, y, ink(c, outline*0.62))
			} else if c, ok := base(x-1, y); ok {
				put(x, y, ink(c, outline*0.7))
			} else if c, ok := base(x+1, y); ok {
				put(x, y, ink(c, outline*0.85))
			} else if c, ok := base(x, y+1); ok {
				put(x, y, ink(c, outline*0.95))
			}
		}
	}
	for _, d := range p.over {
		put(d.x, d.y, d.c)
	}
	return img
}

// blit copies a sprite into a sheet.
func blit(dst *image.NRGBA, src *image.NRGBA, ox, oy int) {
	b := src.Bounds()
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			if c := src.NRGBAAt(b.Min.X+x, b.Min.Y+y); c.A > 0 {
				dst.SetNRGBA(ox+x, oy+y, c)
			}
		}
	}
}

// swayed leans a sprite in the wind: rows slide by up to px pixels, more
// toward the top; the foot row stays put.
func swayed(src *image.NRGBA, foot, px int) *image.NRGBA {
	b := src.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		up := max(0, float64(foot-y)/float64(foot))
		off := int(math.Round(float64(px) * math.Pow(up, 0.9)))
		for x := 0; x < b.Dx(); x++ {
			if s := x - off; s >= 0 && s < b.Dx() {
				dst.SetNRGBA(x, y, src.NRGBAAt(s, y))
			}
		}
	}
	return dst
}

// Ramps of the sprites, from cool shadow to warm light.
var (
	rSkin   = hexes("#8a4a3e", "#b9705a", "#e0a07a", "#f3c49a", "#fde0ba")
	rSkinP  = hexes("#96606a", "#c99290", "#ecc4b4", "#f9ddca", "#fff1e2")
	rSkinB  = hexes("#6a3a34", "#955542", "#bf7f5a", "#d9a077", "#edc096")
	rHairBr = hexes("#331a20", "#542a26", "#7a4230", "#a0603c", "#c48650")
	rHairDk = hexes("#1b1420", "#2c1f28", "#432f32", "#5e4540", "#7b6050")
	rHairSi = hexes("#6a7290", "#929cb4", "#bcc6d4", "#dde4ea", "#f7fafa")
	rHairPk = hexes("#8a2e6a", "#b84584", "#e06a9e", "#f295b8", "#fcc4d4")
	rTunic  = hexes("#6a2438", "#983a3a", "#c85a3c", "#e5834a", "#f7b468")
	rLeathr = hexes("#38202a", "#573430", "#7c4f3a", "#a27048", "#c79660")
	rTrous  = hexes("#28304e", "#36456a", "#4b6084", "#688299", "#8ba7b0")
	rCloth  = hexes("#39405a", "#555f78", "#788396", "#9ea9b2", "#c6cecb")
	rGreen  = hexes("#1a3a44", "#245a4c", "#357a50", "#539a58", "#85bd68")
	rPink   = hexes("#8c3c78", "#ba5c92", "#e288ac", "#f4aec2", "#fdd6da")
	rBoots  = hexes("#1f1624", "#33222c", "#4c3230", "#694838", "#886248")
	rCream  = hexes("#7c6a72", "#a99888", "#cfc2a4", "#e9e0c2", "#fbf6e0")
	rLichen = hexes("#33553e", "#4a7644", "#6c9a4a", "#96ba5a", "#c3d878")
	rHorn   = hexes("#4a3c40", "#6f5c50", "#978266", "#bda983", "#dccca4")
	rWolf   = hexes("#1e2a34", "#303f44", "#475a54", "#647a66", "#8a9e7c")
	rThorn  = hexes("#4a1f30", "#763442", "#a5524a", "#cc7c5a")
	rOwl    = hexes("#3a2430", "#5e3c36", "#875c42", "#b0835a", "#d6ae7c")
	rGold   = hexes("#a8602c", "#d99238", "#f4c452", "#fde58a", "#fffbd0")
	rFur    = hexes("#3c2430", "#5f3b36", "#866046", "#ad865e", "#d2b184")
	rCrow   = hexes("#12121f", "#1e2033", "#2f344e", "#475272", "#6a7c9c")
	rBrambl = hexes("#16302c", "#22483a", "#356338", "#53813e", "#80a24c")
	rStone  = hexes("#393c54", "#535a70", "#747e8c", "#9aa4a8", "#c0c8c0", "#e2e6d4")
	rShell  = hexes("#2c3150", "#434d6c", "#647488", "#8d9fa4", "#bccabc")
	rWood   = hexes("#3a2230", "#5c3a34", "#84583c", "#ac7c4c", "#d2a666", "#eccb8c")
	rRoof   = hexes("#4a1c34", "#742e3c", "#a2463f", "#cb6a48", "#e99a62")
	rStraw  = hexes("#7a5634", "#a87f3e", "#d2ab50", "#ecce74", "#faeaa6")
	rLeaf   = hexes("#1c4a40", "#2c6c44", "#479244", "#74b84c", "#aeda66")
	rLeafY  = hexes("#4a5e2c", "#718a34", "#9db443", "#c8d560", "#e8ee92")
	rGrassS = hexes("#2f6a40", "#478a44", "#6aac4c", "#97cb5c", "#c8e47c")
	rTall   = hexes("#2c7048", "#3f8a48", "#5fa64a", "#8cc454", "#c2e070")
	rReed   = hexes("#3f5a3c", "#5f7c42", "#879e4e", "#b2c066", "#d8dc90")
	rRed    = hexes("#6c1a3c", "#a32c40", "#d8473f", "#f27a54", "#fbb488")
	rOrange = hexes("#84322c", "#b9502a", "#e67c2e", "#f8a848", "#fdd486")
	rWhite  = hexes("#7c7aa4", "#aaaac8", "#d4d4e4", "#f0f0f4", "#ffffff")
	rMoon   = hexes("#404a92", "#6276c0", "#90a8e4", "#bcd2f8", "#eaf6ff")
	rAmber  = hexes("#8a3c1c", "#bd6420", "#ea962c", "#fcc452", "#fff0a0")
	rBerry  = hexes("#2c2264", "#46388e", "#6a58be", "#9a8ae4", "#d4caff")
	rSpud   = hexes("#5e3a30", "#86583c", "#b28350", "#d6ad70", "#eed29c")
	rGlow   = hexes("#1f7a8c", "#3aa8a8", "#74dcc8", "#b4f8e0", "#f0fff6")
	rIron   = hexes("#16141f", "#25232f", "#3c3b48", "#5c5e6a", "#8a9094")
	rSoil   = hexes("#4a2c2c", "#623c30", "#7e5238", "#996a46", "#b58658")
	rSoilW  = hexes("#2c1c28", "#3c262c", "#503430", "#664638", "#7e5a46")
	rBlue   = hexes("#22386c", "#305c92", "#4a88b4", "#78b6d0", "#b4e2ea")
	rPlum   = hexes("#3a2050", "#583070", "#7c4a90", "#a270ac", "#caa0c8")
	rScarf  = hexes("#1c4a5c", "#2a7272", "#46a08a", "#7cc8a0", "#bce8c0")
	eyeInk  = hex("#1c1424")
)
