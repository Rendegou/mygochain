package main

import (
	"github.com/egoist/mygo/ui"
	"math"
	"time"
)

type point struct{ x, y float32 }
type world struct {
	p       *ui.Painter
	x, y, s float32
}

func (w world) iso(a, b, z float32) point { return point{w.x + (a-b)*w.s, w.y + ((a+b)*.49-z)*w.s} }
func (w world) poly(col ui.Color, pts ...point) {
	path := new(ui.Path).MoveTo(pts[0].x, pts[0].y)
	for _, pt := range pts[1:] {
		path.LineTo(pt.x, pt.y)
	}
	w.p.FillPath(path.Close(), col)
}
func (w world) cube(a, b, z, x, y, h float32, c ui.Color) {
	f := func(i, j, k float32) point { return w.iso(a+i*x, b+j*y, z+k*h) }
	w.poly(c.Mix(ui.Hex("#173850"), .17), f(0, 1, 0), f(1, 1, 0), f(1, 1, 1), f(0, 1, 1))
	w.poly(c.Mix(ui.Hex("#183753"), .34), f(1, 0, 0), f(1, 1, 0), f(1, 1, 1), f(1, 0, 1))
	w.poly(c, f(0, 0, 1), f(1, 0, 1), f(1, 1, 1), f(0, 1, 1))
}
func (w world) pine(a, b, h float32, col ui.Color) {
	w.cube(a-.1, b-.1, 0, .2, .2, .57, ui.Hex("#a08266"))
	for i := 0; i < 3; i++ {
		d := h * (.34 - .075*float32(i))
		w.cube(a-d, b-d, .39+float32(i)*h*.32, d*2, d*2, h*.36, col.Mix(ui.Hex("#efffc8"), float32(i)*.18))
	}
}
func (w world) crystal(a, b, z, r float32, col ui.Color) {
	top, base := w.iso(a, b, z+r), w.iso(a, b, z-r)
	l, m, u := w.iso(a-r*.52, b, z), w.iso(a, b+r*.45, z), w.iso(a+r*.52, b, z)
	w.poly(col.Mix(ui.Hex("#ffffff"), .48), top, l, m)
	w.poly(col, top, m, u)
	w.poly(col.Mix(ui.Hex("#87522b"), .25), base, l, m)
	w.poly(col.Mix(ui.Hex("#87522b"), .45), base, m, u)
}
func (g *Game) scene(p *ui.Painter, r ui.Rect, t palette) {
	s := min(r.W/10.7, r.H/7.9)
	if s < 1 {
		return
	}
	w := world{p, r.X + r.W*.5, r.Y + r.H*.54, s}
	white := ui.Hex("#ffffff")
	gold := ui.Hex("#ffca59")
	pine := t.tree
	switch g.chapter() % 5 {
	case 1:
		pine = ui.Hex("#bc7640")
		t.grass = ui.Hex("#f6d48e")
	case 2:
		pine = ui.Hex("#7e73bc")
		t.grass = ui.Hex("#c2b5ee")
	case 3:
		pine = ui.Hex("#5898a9")
		t.grass = ui.Hex("#cdf0f5")
	case 4:
		pine = ui.Hex("#cf798d")
		t.grass = ui.Hex("#ffd2cf")
	}
	for x := r.X + 12; x < r.X+r.W; x += 22 {
		for y := r.Y + 11; y < r.Y+r.H; y += 22 {
			p.Fill(ui.Rect{X: x, Y: y, W: 1.6, H: 1.6}, t.sub.Alpha(.17), 1)
		}
	}
	// Drifting islands and their hanging stone strata.
	for _, a := range []float32{-1, 1} {
		u, v := a*1.94-1.6, -a*1.94-1.6
		w.cube(u-.3, v-.3, -.5, .6, .6, .65, t.stone)
		w.cube(u-.55, v-.55, .15, 1.1, 1.1, .23, t.grass)
		if a < 0 {
			w.pine(u, v, .86, pine)
		} else {
			w.crystal(u, v, 1.04, .42, gold)
		}
	}
	for _, k := range []float32{1, .77, .52} {
		path := new(ui.Path)
		for i := 0; i < 44; i++ {
			a := float64(i) * math.Pi / 22
			x := w.x + float32(math.Cos(a))*s*3.75*k
			y := w.y + s*2.19 + float32(math.Sin(a))*s*.68*k
			if i == 0 {
				path.MoveTo(x, y)
			} else {
				path.LineTo(x, y)
			}
		}
		p.FillPath(path.Close(), t.sub.Alpha(.055))
	}
	for layer := 0; layer < 9; layer++ {
		for i := -2; i <= 2; i++ {
			j := layer - i - 4
			if j < -2 || j > 2 || i*i+j*j > 6 {
				continue
			}
			a, b := float32(i)-.5, float32(j)-.5
			depth := .64 + float32((i*7+j*3+20)%4)*.16
			w.cube(a, b, -depth-.24, 1, 1, depth, t.stone.Mix(t.bg, float32((layer+2)%3)*.09))
			w.cube(a, b, -.26, 1, 1, .26, t.grass.Mix(white, float32((layer+i+3)%3)*.065))
		}
	}
	w.pine(-1.84, -.92, 2.08, pine)
	w.pine(-1.97, .12, 1.29, pine.Mix(t.accent, .26))
	w.pine(.1, -1.96, 1.44, pine)
	// A little relay tower with a pennant.
	w.cube(.74, -1.64, 0, .75, .75, .36, t.stone)
	w.cube(1.06, -1.33, .36, .11, .11, 1.9, t.ink)
	w.cube(1.17, -1.33, 1.69, .81, .1, .51, gold)
	w.cube(1.88, -1.33, 1.63, .29, .1, .39, ui.Hex("#f79758"))
	w.cube(1.035, -1.36, 2.21, .16, .16, .16, gold)
	idx := g.at - starts[g.chapter()]
	for i := 0; i < 6; i++ {
		a, b := -1.34+float32(i)*.58, 1.42-float32(i)*.11
		if i == 5 {
			b -= .33
		}
		col := t.bg.Mix(white, .68)
		if i <= idx {
			col = t.accent.Mix(white, .18)
		}
		w.cube(a-.24, b-.24, .01, .48, .48, .09, col)
		if i == idx {
			w.crystal(a, b, .48, .24, gold)
		}
	}
	for _, a := range [][2]float32{{-1.25, .48}, {1.88, .04}, {-.6, -1.7}, {-1.5, 1.25}, {.38, 1.99}} {
		w.cube(a[0], a[1], 0, .1, .1, .22, pine)
		w.cube(a[0]-.04, a[1]-.04, .22, .18, .18, .14, gold)
	}
	// Build the mascot from solid blocks, keeping its feet on the platform.
	elapsed := time.Since(g.win).Seconds()
	bounce := float32(0)
	if elapsed >= 0 && elapsed < 1.15 {
		p.After(time.Second / 30)
		bounce = float32(math.Abs(math.Sin(elapsed*8)) * (1 - elapsed/1.15) * .8)
		for i := 0; i < 25; i++ {
			a := float64(i) * 2.4
			d := float32(elapsed) * 2.4
			w.crystal(float32(math.Cos(a))*d, float32(math.Sin(a))*d, 1.4+float32(3*elapsed-3.6*elapsed*elapsed)+float32(i%4)*.3, .095, []ui.Color{gold, t.accent, pine}[i%3])
		}
	}
	z := bounce
	coat := t.accent.Mix(white, .24)
	ink := ui.Hex("#183448")
	for _, a := range []float32{-.52, .16} {
		w.cube(a, -.21, z, .34, .62, .22, ink)

	}
	w.cube(-.81, .38, z+.38, .2, .29, .34, coat)
	w.cube(-.63, -.61, z+.19, 1.26, 1.19, 1.09, coat)
	for _, a := range []float32{-.56, .27} {
		w.cube(a, -.15, z+1.28, .29, .27, .24, coat)
		w.cube(a+.06, .12, z+1.32, .17, .02, .14, ui.Hex("#ffc4bc"))
	}
	w.cube(-.52, .57, z+.34, 1.04, .09, .82, white)
	for _, a := range []float32{-.36, .22} {
		w.cube(a, .66, z+.77, .12, .035, .21, ink)
		w.cube(a, .695, z+.9, .045, .02, .068, white)
		w.cube(a-.03, .665, z+.63, .19, .03, .08, ui.Hex("#ffa5a2"))
	}
	w.cube(-.11, .67, z+.57, .22, .025, .045, ink)
	w.cube(-.06, .68, z+.47, .11, .025, .12, white)
	w.cube(.62, -.27, z+.4, .22, .42, .46, coat)

}
