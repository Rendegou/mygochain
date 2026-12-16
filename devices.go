package main

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"strings"
)

func (g *Game) currentDevice() device {
	a := &g.trail
	if len(a.run.steps) == 0 || len(g.class.frames) == 0 {
		return device{}
	}
	if !a.playing {
		return g.class.frames[len(g.class.frames)-1]
	}
	return g.class.frames[min(a.index, len(g.class.frames)-1)]
}
func (v voxel) caption(x, y, z float32, text string) {
	if len([]rune(text)) > 12 {
		text = string([]rune(text)[:10]) + "…"
	}
	pt := v.at(x, y, z)
	w, h := v.p.MeasureText(400, ui.Span{Text: text, Size: 13})
	v.p.Fill(ui.Rect{X: pt.x - w/2 - 6, Y: pt.y - h/2 - 3, W: w + 12, H: h + 6}, hue("#24495e").Alpha(.93), 6)
	v.p.Text(pt.x-w/2, pt.y-h/2, text, 13, hue("#ffffff"))
}
func (v voxel) machine(m mission, i int, d device) {
	ch := m.terrain[i]
	slot := strings.Count(m.terrain[:i+1], string(ch)) - 1
	x := float32(i)
	u := v.local(x, 0, .06, 1)
	mint, blue, red, gold, metal, white := hue("#74e3ab"), hue("#429fc6"), hue("#ff7779"), hue("#ffc553"), hue("#577289"), hue("#fff8db")
	col := gold
	if d.active {
		if d.ready {
			col = mint
		} else {
			col = red
		}
	}
	switch ch {
	case '=':
		if d.level > slot {
			for n := -2; n <= 2; n++ {
				u.center(float32(n)*.2, 0, -.067, .186, .85, .08, hue("#dfab70"))
			}
			for _, j := range []float32{-.39, .39} {
				u.center(-.42, j, -.12, .085, .085, .23, hue("#9f7454"))
			}
		}
	case 'x', 'g':
		open := d.ready
		if ch == 'x' {
			open = d.level != 0
		}
		for _, j := range []float32{-.37, .37} {
			u.center(0, j, 0, .14, .14, .83, metal)
			u.center(0, j, .82, .18, .18, .14, col)
		}
		if !open {
			for j := 0; j < 6; j++ {
				cc := red
				if j%2 == 0 {
					cc = white
				}
				u.center(0, -.315+float32(j)*.126, .39, .11, .126, .17, cc)
			}
		}
		if ch == 'x' {
			q := float32(-.46)
			if open {
				q = .42
			}
			u.center(q, .03, 0, .3, .38, .32, red)
			u.center(q, .04, .32, .12, .15, .09, metal)
			u.center(q, .23, .14, .12, .03, .08, white)
		}
	case 'b', 's':
		if m.op == "stack" {
			u.tower(d, col)
			return
		}
		u.center(0, 0, 0, .8, .67, .085, metal)
		label := "?"
		loaded := slot < len(d.parts)
		if loaded {
			label = d.parts[slot]
		}
		if m.op == "link" || m.op == "locate" {
			label = fmt.Sprint(slot)
			loaded = true
			if m.op == "locate" && (!d.active || d.level != slot) {
				col = blue
			}
			if slot > 0 && d.ready && m.op == "link" {
				u.center(-.5, 0, .26, .5, .13, .13, mint)
			}
		}
		if loaded {
			u.center(0, 0, .08, .61, .55, .52, col)
			u.center(0, 0, .09, .105, .565, .53, white)
			u.center(0, 0, .355, .627, .565, .09, metal)
		}
		u.caption(0, 0, .81, label)
	case 'l':
		u.tower(d, col)
	case 'c':
		u.center(0, 0, .03, .68, .53, .24, metal)
		u.center(0, 0, .26, .44, .43, 1.06, blue)
		n := max(1, min(8, d.total))
		lit := 0
		if d.active {
			lit = min(n, max(0, d.level)*n/max(1, d.total))
		}
		for j := 0; j < n; j++ {
			cc := metal
			if j < lit {
				cc = gold
			}
			u.center(0, .23, .32+float32(j)*.94/float32(n), .31, .045, .68/float32(n), cc)
		}
		u.center(0, 0, 1.30, .56, .56, .18, col)
		u.caption(0, 0, 1.71, fmt.Sprintf("%d / %d", d.level, d.total))
	case 'w':
		u.center(0, 0, 0, .74, .54, .4, hue("#ad6b43"))
		u.center(0, 0, .28, .77, .56, .095, gold)
		u.center(0, .31, .21, .145, .065, .151, col)
		open := d.active
		if m.op == "spend" && slot < len(d.parts) {
			open = d.parts[slot] == "false"
		}
		if !open {
			u.center(0, 0, .41, .77, .56, .16, hue("#d99450"))
		} else {
			u.center(0, -.26, .4, .78, .12, .41, hue("#d99450"))
			count := max(0, min(7, d.level))
			if m.op == "audit" {
				count = 3
			}
			if m.op == "spend" {
				count = 0
			}
			for j := 0; j < count; j++ {
				u.center(-.12, 0, .40+.056*float32(j), .23, .22, .057, gold)
			}
		}
		if d.active {
			s := d.value
			if m.op == "spend" && slot < len(d.parts) {
				s = d.parts[slot]
			}
			u.caption(0, 0, 1.05, s)
		}
	case 'm':
		for j := 0; j < 3; j++ {
			u.center(float32(j-1)*.22, 0, 0, .25, .48, []float32{.35, .62, .22}[j], metal)
		}
		cc := blue
		if d.active && d.level%strings.Count(m.terrain, "m") == slot {
			cc = col
			u.caption(0, 0, 1.15, fmt.Sprint(d.level))
		}
		u.center(0, 0, .62, .24, .22, .25, cc)
	case 't':
		u.center(0, 0, 0, .12, .12, .54, metal)
		for _, off := range []float32{-.19, .19} {
			u.center(off, 0, .35, .27, .31, .26, blue)
		}
		u.center(0, 0, .55, .49, .13, .12, col)
		if d.active {
			u.center(0, 0, .70, .28, .33, .32, col)
		}
		if d.ready && slot > 0 {
			u.center(-.5, 0, .8, .85, .072, .072, mint)
		}
	case 'r':
		for _, off := range []float32{-.22, .22} {
			u.center(0, off, 0, 1, .08, .05, metal)
		}
		for _, off := range []float32{-.35, 0, .35} {
			u.center(off, 0, .025, .07, .65, .05, hue("#ac815a"))
		}
		active := d.active && (m.op != "relay" || d.level%max(1, strings.Count(m.terrain, "r")) == slot)
		if active {
			u.center(0, 0, .11, .61, .56, .27, col)
			u.center(-.12, 0, .37, .29, .43, .27, white)
			u.caption(0, 0, .87, d.value)
		}
	}
}
func (v voxel) tower(d device, col ui.Color) {
	n := max(0, min(6, d.level))
	for h := 0; h < n; h++ {
		v.center(0, 0, float32(h)*.22, .65, .55, .204, hue("#5ca7bd"))
	}
	y := float32(n) * .22
	v.center(0, 0, y, .79, .71, .1, col)
	v.caption(0, 0, y+.37, fmt.Sprint(d.level))
}
func (g *Game) marker(v voxel, i int) {
	// High-visibility floating beacon above the focused tile or device.
	p := v.at(float32(i), 0, 1.38)
	if g.Classic && missions[g.at].terrain[i] == 'c' {
		p.y -= .63 * v.s
	}
	text := "看这里"
	w, h := v.p.MeasureText(600, ui.Span{Text: text, Size: 12})
	boxW, boxH := w+16, h+8
	x, y := p.x-boxW/2, p.y-boxH-10
	beacon := hue("#d9532f")
	v.p.Fill(ui.Rect{X: x, Y: y + 2, W: boxW, H: boxH}, hue("#1c1b1a").Alpha(.18), 8)
	v.p.Fill(ui.Rect{X: x, Y: y, W: boxW, H: boxH}, beacon, 8)
	world{p: v.p}.poly(beacon, point{p.x - 6, y + boxH - 1}, point{p.x + 6, y + boxH - 1}, point{p.x, y + boxH + 7})
	v.p.Text(x+8, y+4, text, 12, hue("#fffcf0"))
}
