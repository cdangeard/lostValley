package main

import "image"

// people.png: everyone who walks on two legs, 24 × 32 frames, feet at
// (12, 30). Three rows each (facing down, up, right; left is mirrored), one
// column per pose.
const (
	manW, manH = 24, 32
	manFoot    = 30

	poseIdle   = 0 // 2 frames, breathing
	poseWalk   = 2 // 4 frames
	poseWork   = 6 // 3 frames: raise, strike, recover
	poseCount  = 9
	peopleRows = 4 * 3
)

type look struct {
	skin, hair, top, legs, boots []rgba
	beard, apron, robe, ears     bool
	longHair, wings, scarf       bool
	broad                        float64
	small                        float64 // lowers the head: a shorter person
}

func looks() []look {
	return []look{
		{skin: rSkin, hair: rHairBr, top: rTunic, legs: rTrous, boots: rBoots, scarf: true},
		{skin: rSkinB, hair: rHairDk, top: rCloth, legs: rLeathr, boots: rBoots, beard: true, apron: true, broad: 1},
		{skin: rSkinP, hair: rHairSi, top: rGreen, legs: rGreen, boots: rBoots, robe: true, ears: true, longHair: true},
		{skin: rSkinP, hair: rHairPk, top: rPink, legs: rPlum, boots: rPlum, wings: true, small: 2},
	}
}

func drawPeople() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, manW*poseCount, manH*peopleRows))
	for i, l := range looks() {
		for d, dir := range []string{"down", "up", "side"} {
			for pose := 0; pose < poseCount; pose++ {
				blit(img, drawPerson(l, dir, pose), pose*manW, (i*3+d)*manH)
			}
		}
	}
	return img
}

// drawPerson draws one frame. The body is a stack of shapes, back to front.
func drawPerson(l look, dir string, pose int) *image.NRGBA {
	p := newPaint(manW, manH)
	bob, step, swing := 0.0, 0.0, 0.0 // body height, stride (-1..1), work arm
	switch {
	case pose == 1:
		bob = 1
	case pose >= poseWalk && pose < poseWork:
		k := pose - poseWalk
		step = []float64{1, 0, -1, 0}[k]
		if k%2 == 1 {
			bob = -1
		}
	case pose >= poseWork:
		swing = float64(pose - poseWork + 1)
		bob = []float64{-1, 1, 0}[pose-poseWork]
	}
	const cx = 12.0
	by := 17 + l.small + bob         // shoulders
	hy := 10.5 + l.small + bob       // middle of the head
	hip := 25 + l.small*0.5 + bob*.5 // top of the legs
	w := 4.2 + l.broad

	wing := func() {
		c := []rgba{hex("#8cc4e6"), hex("#bfe6f4"), hex("#ecfbff")}
		f := bob * 0.8
		if dir == "side" {
			p.ellipse(cx-6, by+1-f, 3.6, 4.6, c)
			p.ellipse(cx-5.5, by+6, 2.4, 3, c)
			return
		}
		for _, s := range []float64{-1, 1} {
			p.ellipse(cx+s*7.4, by+0.5-f, 3.6, 4.6, c)
			p.ellipse(cx+s*6.4, by+6, 2.6, 3, c)
		}
	}
	leg := func(x, dx, lift float64) {
		if l.robe {
			p.limb(x+dx, manFoot-1.6-lift, 1.6, x+dx+0.6, manFoot-1.4-lift, 1.5, l.boots)
			return
		}
		p.limb(x, hip, 1.9, x+dx, manFoot-3-lift, 1.7, l.legs)
		p.box(x+dx-1.9, manFoot-4-lift, 3.9, 4, 0.7, 0.4, l.boots)
	}
	arm := func(sx, hx, hy float64) {
		p.limb(sx, by+2, 1.7, hx, hy, 1.5, l.top)
		p.ellipse(hx, hy+0.8, 1.4, 1.4, l.skin)
	}
	torso := func() {
		if l.robe {
			p.poly(l.top, 0.62, [2]float64{cx - w, by + 1}, [2]float64{cx + w, by + 1}, [2]float64{cx + w + 1.6, manFoot - 1}, [2]float64{cx - w - 1.6, manFoot - 1})
			p.shift(func(x, y int) float64 {
				if float64(y) > by+1 && float64(y) < manFoot-1 {
					return -0.05*(float64(x)-cx)/2 - 0.012*(float64(y)-by)
				}
				return 0
			})
			p.box(cx-w-1.4, manFoot-3, 2*w+2.8, 1, 0.95, 0, rGold)
		} else {
			p.shape(l.top, func(x, y float64) (float64, bool) {
				nx, ny := (x-cx)/w, (y-(by+4.5))/5.2
				return 0.62 - 0.28*nx - 0.16*ny, nx*nx*nx*nx+ny*ny*ny*ny <= 1
			})
		}
		p.box(cx-w, by+7, 2*w, 1, 0.45, 0, rLeathr) // the belt
		if dir != "up" {
			p.dot(int(cx), int(by+7), rGold[3])
		}
	}

	switch dir {
	case "down", "up":
		s := 1.0
		if dir == "up" {
			s = -1
		}
		if l.wings && dir == "down" {
			wing()
		}
		if l.longHair && dir == "down" {
			p.limb(cx-4.6, hy, 2.6, cx-4.4, by+6, 1.8, l.hair)
			p.limb(cx+4.6, hy, 2.6, cx+4.4, by+6, 1.8, l.hair)
		}
		// The foot in front is drawn lower, the one behind lifts.
		leg(cx-2.3, 0, max(0, step)*2)
		leg(cx+2.3, 0, max(0, -step)*2)
		if swing == 0 {
			arm(cx-w-0.6, cx-w-1.2, by+6-step*s*1.3)
			arm(cx+w+0.6, cx+w+1.2, by+6+step*s*1.3)
			torso()
		} else {
			hx, hyy := cx+3.0, by-5.0 // raised
			if swing == 2 {
				hx, hyy = cx+1.0, by+7
			} else if swing == 3 {
				hx, hyy = cx+2.5, by+6
			}
			if dir == "up" {
				arm(cx+w, hx, min(hyy, by+3))
				torso()
				arm(cx-w-0.6, cx-w-1, by+5)
			} else {
				torso()
				arm(cx-w-0.4, hx-3, hyy)
				arm(cx+w+0.4, hx, hyy)
			}
		}
	default: // facing right
		if l.wings {
			wing()
		}
		if l.longHair {
			p.limb(cx-3.5, hy+1, 3, cx-3.8, by+7, 2, l.hair)
		}
		back := func() { leg(cx-0.4, -step*3, max(0, -step)*0.8) }
		front := func() { leg(cx+0.4, step*3, max(0, step)*0.8) }
		back()
		if swing == 0 {
			arm(cx+0.5, cx+0.5+step*2.6, by+6)
		}
		front()
		w -= 0.7
		torso()
		switch swing {
		case 0:
			arm(cx-0.5, cx-0.5-step*2.8, by+6)
		case 1:
			arm(cx, cx+1, by-5)
		case 2:
			arm(cx, cx+6.5, by+4.5)
		case 3:
			arm(cx, cx+5, by+6)
		}
	}

	if l.apron && dir != "up" {
		x0, ww := cx-3.0, 6.0
		if dir == "side" {
			x0, ww = cx, 3.6
		}
		p.box(x0, by+3, ww, 9, 0.6, 0.25, rLeathr)
	}
	if l.scarf {
		p.ellipse(cx, by+0.8, 4.2, 1.8, rScarf)
		if dir == "up" {
			p.box(cx-3, by+1, 2, 5, 0.6, 0.3, rScarf)
		} else if dir == "side" {
			p.limb(cx-3, by+1, 1.2, cx-6-step*step, by+3+bob, 1, rScarf)
		}
	}
	drawHead(p, l, dir, cx, hy, pose)
	if l.wings && dir == "up" {
		wing()
	}
	return p.finish(0.9)
}

func drawHead(p *paint, l look, dir string, cx, hy float64, pose int) {
	ix, iy := int(cx), int(hy)
	if l.ears {
		if dir != "side" {
			p.poly(l.skin, 0.7, [2]float64{cx - 5, hy}, [2]float64{cx - 9.6, hy - 1.6}, [2]float64{cx - 5, hy + 3})
			p.poly(l.skin, 0.5, [2]float64{cx + 5, hy}, [2]float64{cx + 9.6, hy - 1.6}, [2]float64{cx + 5, hy + 3})
		}
	}
	// The skull, a little flat on top, wide at the cheeks.
	p.shape(l.skin, func(x, y float64) (float64, bool) {
		nx, ny := (x-cx)/6.1, (y-hy)/5.8
		return 0.74 - 0.2*nx - 0.12*ny, nx*nx+ny*ny*(0.8+0.2*ny*ny) <= 1
	})
	hair := func(f func(nx, ny float64) bool) {
		p.shape(l.hair, func(x, y float64) (float64, bool) {
			nx, ny := (x-cx)/6.6, (y-hy+0.6)/6.6
			return lit(nx*0.9, ny*0.95) - 0.04, nx*nx+ny*ny <= 1 && f(nx, ny)
		})
	}
	blush := mix(l.skin[2], hex("#e8707a"), 0.35)
	switch dir {
	case "up":
		hair(func(nx, ny float64) bool { return ny < 0.72 })
		p.shift(func(x, y int) float64 { // strands
			if y > iy-5 && y < iy+5 && (x*3+y)%7 == 0 {
				return -0.1
			}
			return 0
		})
	case "down":
		// A parted fringe, locks down the temples.
		hair(func(nx, ny float64) bool {
			fringe := -0.22 + 0.3*nx*nx - 0.16*nx
			return ny < fringe || (nx < -0.76 || nx > 0.76) && ny < 0.42
		})
		for _, x := range []int{ix - 3, ix + 2} {
			p.dot(x, iy+1, eyeInk)
			p.dot(x, iy+2, eyeInk)
		}
		p.dot(ix-4, iy+1, l.skin[4])
		p.dot(ix+3, iy+1, l.skin[4])
		p.dot(ix-4, iy+3, blush)
		p.dot(ix+3, iy+3, blush)
		if l.beard {
			p.shape(l.hair, func(x, y float64) (float64, bool) {
				nx, ny := (x-cx)/5.4, (y-hy-3)/4.6
				return 0.55 - 0.3*ny - 0.15*nx, nx*nx+ny*ny <= 1 && ny > -0.05+0.3*(0.3-nx*nx)
			})
			p.dot(ix-1, iy+4, l.skin[1])
			p.dot(ix, iy+4, l.skin[1])
		}
	default:
		if l.ears {
			p.poly(l.skin, 0.6, [2]float64{cx - 1, hy - 0.5}, [2]float64{cx - 5.5, hy - 3}, [2]float64{cx + 0.5, hy + 2.5})
		}
		hair(func(nx, ny float64) bool {
			return ny < -0.3+0.12*nx || nx < -0.12 && ny < 0.6 || nx < 0.1 && ny < 0.1
		})
		p.dot(ix+3, iy+1, eyeInk)
		p.dot(ix+3, iy+2, eyeInk)
		p.dot(ix+3, iy+3, blush)
		p.dot(ix+2, iy+3, blush)
		p.dot(ix+6, iy+2, l.skin[2]) // the nose
		if l.beard {
			p.shape(l.hair, func(x, y float64) (float64, bool) {
				nx, ny := (x-cx-1.5)/4.8, (y-hy-3)/4.4
				return 0.5 - 0.3*ny, nx*nx+ny*ny <= 1 && ny > 0
			})
		}
	}
	if l.wings { // two antennae with a glint
		for _, s := range []int{-2, 1} {
			p.dot(ix+s, iy-7, l.hair[1])
			p.dot(ix+s, iy-8, rGold[3])
		}
	}
}
