package main

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"math"
	"strings"
)

var hue = ui.Hex

// Oblique orthographic camera. Ground axes project in different directions,
// so the top, front and right side of the Gopher stay visible during a jump.
type voxel struct {
	p       *ui.Painter
	x, y, s float32
}

func (v voxel) at(x, y, z float32) point {
	return point{v.x + v.s*(x-.48*y), v.y + v.s*(.205*x+.427*y-z)}
}
func (v voxel) local(x, y, z, k float32) voxel {
	a := v.at(x, y, z)
	return voxel{v.p, a.x, a.y, v.s * k}
}
func (v voxel) box(x, y, z, w, d, h float32, col ui.Color) {
	f := func(i, j, k float32) point { return v.at(x+i*w, y+j*d, z+k*h) }
	face := world{p: v.p}
	face.poly(col.Mix(hue("#24425d"), .12), f(0, 1, 0), f(1, 1, 0), f(1, 1, 1), f(0, 1, 1))
	face.poly(col.Mix(hue("#153f61"), .33), f(1, 0, 0), f(1, 1, 0), f(1, 1, 1), f(1, 0, 1))
	face.poly(col, f(0, 0, 1), f(1, 0, 1), f(1, 1, 1), f(0, 1, 1))
}
func (v voxel) center(x, y, z, w, d, h float32, c ui.Color) { v.box(x-w/2, y-d/2, z, w, d, h, c) }
func (v voxel) tree(x, y, k float32, c ui.Color) {
	a := v.local(x, y, 0, k)
	a.center(0, 0, 0, .16, .16, .55, hue("#ab7557"))
	for j := 0; j < 3; j++ {
		i := float32(j)
		d := .72 - .16*i
		a.center(0, 0, .4+i*.28, d, d, .31, c.Mix(hue("#eaff97"), .17*i))
	}
}
func (v voxel) blossom(x, y, k float32, c ui.Color) {
	a := v.local(x, y, 0, k)
	a.center(0, 0, 0, .035, .035, .17, hue("#469965"))
	a.center(0, 0, .13, .15, .06, .07, c)
	a.center(0, 0, .13, .06, .15, .07, c)
	a.center(0, 0, .2, .05, .05, .02, hue("#ffc652"))
}
func (v voxel) fruit() {
	v.center(0, 0, .012, .42, .37, .02, hue("#cca667"))
	for j, d := range []float32{.18, .32, .45, .38} {
		v.center(0, 0, .08+float32(j)*.11, d, d*.86, .12, hue([]string{"#dc3b52", "#f74454", "#ff5963", "#ff7775"}[j]))
	}
	for _, x := range []float32{-.135, 0, .135} {
		v.box(x-.017, .193, .345, .037, .018, .05, hue("#ffe5a8"))
	}
	for _, x := range []float32{-.07, .07} {
		v.box(x-.019, .138, .235, .038, .012, .046, hue("#fff1a7"))
	}
	v.center(0, 0, .53, .17, .45, .047, hue("#359b55"))
	v.center(0, 0, .53, .44, .14, .054, hue("#65c64f"))
	v.center(0, 0, .58, .062, .065, .12, hue("#448859"))
}

// Adapted from the supplied prototype's drawVoxelGopher. Dimensions are
// expressed in model space relative to the feet, including the facial details.
func (v voxel) buddy(happy, blink, wet bool, leg float32) {
	blue := hue("#74d4e8")
	belly := hue("#fff7df")
	white := hue("#ffffff")
	ink := hue("#23384a")
	pink := hue("#ff9fa4")
	for _, x := range []float32{-1, 1} {
		v.center(.205*x, .076, .006+.035*(1+x*leg), .215, .31, .105, hue("#ffcb94"))
	}
	v.center(0, 0, .12, .68, .51, .73, blue)
	v.center(0, 0, .20, .77, .56, .69, blue)
	v.center(0, 0, .86, .67, .48, .075, hue("#81dced"))
	v.box(-.22, .279, .16, .44, .022, .29, belly)
	v.box(-.155, .283, .45, .31, .02, .055, belly)
	for _, x := range []float32{-1, 1} {
		v.center(.302*x, -.018, .84, .165, .16, .185, blue)
		v.center(.30*x, .061, .9, .093, .027, .095, pink)
	}
	for _, x := range []float32{-1, 1} {
		eye := x*.184 + .018
		v.center(eye, .288, .568, .277, .088, .229, white)
		v.center(eye, .287, .535, .212, .09, .295, white)
		if happy || blink {
			v.center(eye, .341, .673, .095, .016, .032, ink)
			for _, dir := range []float32{-1, 1} {
				v.center(eye+dir*.055, .341, .635, .03, .016, .048, ink)
			}
		} else {
			v.center(eye+.026, .342, .608, .119, .02, .145, ink)
			v.center(eye+.01, .354, .69, .041, .009, .04, white)
			v.center(eye+.057, .355, .628, .02, .008, .018, hue("#b3effe"))
		}
		v.center(.265*x, .291, .488, .105, .019, .046, pink)
		if wet {
			v.center(eye, .343, .464, .04, .025, .092, hue("#5abbff"))
		}
	}
	v.center(.018, .32, .442, .263, .102, .124, hue("#ffcf9f"))
	v.center(.017, .376, .518, .116, .042, .065, ink)
	v.center(.017, .38, .37, .145, .023, .093, ink)
	for _, side := range []float32{-1, 1} {
		v.center(.017+side*.034, .405, .376, .061, .026, .087, white)
	}
	v.center(-.397, .149, .256, .112, .14, .175, blue)
	v.center(.413, .115, .26+.034*leg, .116, .133, .15, blue)
	v.center(.427, .126, .235+.034*leg, .108, .126, .079, hue("#ffcf9f"))
}
func logo(p *ui.Painter, r ui.Rect) { voxel{p, r.X + 20, r.Y + 32, 30}.buddy(false, false, false, 0) }
func bubble(p *ui.Painter, r ui.Rect, x, y float32, s string) {
	s = strings.Join(strings.Fields(s), " ")
	rs := []rune(s)
	if len(rs) > 17 {
		s = string(rs[:16]) + "…"
	}
	w, h := p.MeasureText(500, ui.Span{Text: s, Size: 16})
	left := max(r.X+10, min(x-w/2-17, r.X+r.W-w-44))
	white := hue("#ffffff")
	y = max(r.Y+18, y)
	p.Fill(ui.Rect{X: left, Y: y - 9, W: w + 34, H: h + 21}, hue("#456375").Alpha(.12), 14)
	p.Fill(ui.Rect{X: left, Y: y - 12, W: w + 34, H: h + 21}, white, 14)
	world{p: p}.poly(white, point{x - 8, y + h + 7}, point{x, y + h + 17}, point{x + 8, y + h + 7})
	p.Text(left+17, y, s, 16, hue("#244653"))
}
func ground(r ui.Rect, n int) voxel {
	d := min(r.W/(float32(n)+1.62), r.H/4.65)
	offset := float32(n-1) * d / 2
	return voxel{nil, r.X + r.W*.5 - offset, r.Y + r.H*.58 - offset*.205, d}
}
func hitTile(r ui.Rect, n int, x, y float32) int {
	v := ground(ui.Rect{W: r.W, H: r.H}, n)
	i := int(math.Round(float64((x - v.x) / v.s)))
	if i < 0 || i >= n {
		return -1
	}
	pt := v.at(float32(i), 0, 0)
	if y < pt.y-v.s*.83 || y > pt.y+v.s*.7 {
		return -1
	}
	return i
}
func (g *Game) meadow(p *ui.Painter, r ui.Rect) {
	a := &g.trail
	l := outings[g.Stop]
	theme := g.Stop
	dstate := device{}
	if g.Classic {
		l.terrain = missions[g.at].terrain
		theme = g.chapter() % 3 * 4
		dstate = g.currentDevice()
		if !dstate.active {
			dstate.total = missions[g.at].state("", runs[g.at][0]()).total
		}
	}
	n := len(l.terrain)
	v := ground(r, n)
	v.p = p
	p.FillGradient(r, ui.LinearGradient{From: hue("#c9e9f6"), To: hue("#f4f9ed"), Angle: 164}, 0)
	white := hue("#ffffff")
	pine := hue("#48a784")
	grass := hue("#a2d999")
	earth := hue("#af8461")
	if theme >= 4 && theme < 8 {
		pine = hue("#e8916a")
		grass = hue("#e4d47e")
	}
	if theme >= 8 {
		pine = hue("#649dac")
		grass = hue("#bce7cd")
	}
	for j, pos := range [][3]float32{{.12, .18, .59}, {.87, .205, .81}, {.56, .10, .33}} {
		cl := voxel{p, r.X + r.W*pos[0], r.Y + r.H*pos[1], min(r.W, r.H) * .126 * pos[2]}
		cl.center(0, 0, 0, 1.64, .55, .25, white)
		cl.center(-.22, .04, .24, .57, .46, .32, white)
		if j != 2 {
			cl.center(.27, .02, .23, .43, .42, .15, white)
		}
	}
	for j := 0; j < 2; j++ {
		x := r.X + r.W*(.075+.84*float32(j))
		y := r.Y + r.H*(.69-.31*float32(j))
		is := voxel{p, x, y, min(r.W, r.H) * .095}
		is.center(0, 0, -.52, .7, .7, .45, hue("#aac4cb"))
		is.center(0, 0, -.15, 1, 1, .18, grass)
		is.tree(0, 0, .8, pine)
	}
	// Draw rows from back to front. Water has a lower surface, recessed into the bank.
	for j := -1; j <= 1; j++ {
		for i, t := range l.terrain {
			x, y := float32(i), float32(j)
			depth := .59 + .12*float32((i*7+j+3)%3)
			if j == 1 {
				y = .77
			}
			d := float32(1)
			if j == 1 {
				d = .54
			}
			v.center(x, y, -depth, .999, d, depth-.16, earth)
			if j == 0 && (t == '~' || t == '=') {
				v.center(x, y, -.16, 1, 1, .095, hue("#52c6df"))
				for k := 0; k < 3; k++ {
					v.center(x+float32((k+1)%3)*.22-.25, y+.25*float32(k-1), -.064, .24, .054, .021, hue("#bef7ff"))
				}
			} else {
				col := grass.Mix(white, .06*float32((i+2+j)%3))
				v.center(x, y, -.163, 1, d, .163, col)
				if j == 0 {
					v.center(x, 0, 0, .91, .92, .03, hue("#efd398"))
					v.center(x, 0, .03, .89, .90, .025, hue("#ffe9b4"))
					v.center(x+.23, .27, .06, .12, .09, .012, hue("#f6d598"))
				} else if j < 0 {
					if g.Classic && i != 0 && i != n-1 {
						continue
					}
					if i == 0 || i == n-1 || i%3 == 1 {
						v.tree(x-.12, -1.1, .82+float32(i%3)*.24, pine)
					}
					if i%2 == 0 {
						v.tree(x+.26, -.83, .57, pine.Mix(white, .2))
					}
				} else {
					v.blossom(x+.24, .81, .82, white)
					v.blossom(x-.24, .68, .58, hue("#ffbc56"))
					v.center(x+.03, 1.046, -.355, .17, .021, .09, hue("#cda17d"))
				}
			}
		}
	}
	step, f := a.pose()
	pos := float32(step.from) + float32(step.to-step.from)*f
	eaten := step.to
	if f < 1 {
		eaten = step.from
	}
	for i, ch := range l.terrain {
		x := float32(i)
		if ch == '*' && i > eaten {
			v.local(x, 0, .05, .81).fruit()
		}
		if g.Classic {
			v.machine(missions[g.at], i, dstate)
		}
		if g.class.pin == i+1 {
			g.marker(v, i)
		}
		pt := v.at(x, .57, .16)
		numText := fmt.Sprint(i)
		nw, nh := p.MeasureText(600, ui.Span{Text: numText, Size: 12})
		p.Fill(ui.Rect{X: pt.x - 12, Y: pt.y - 11, W: 24, H: 22}, hue("#1c1b1a").Alpha(.14), 7)
		p.Fill(ui.Rect{X: pt.x - 12, Y: pt.y - 12, W: 24, H: 22}, hue("#fffcf0").Alpha(.95), 7)
		p.Text(pt.x-nw/2, pt.y-1-nh/2, numText, 12, toneTealInk)
	}
	arc := float32(math.Sin(math.Pi * float64(f)))
	z := float32(.07)
	if step.kind == "jump" {
		z += arc * .69
	} else if step.kind == "walk" {
		z += arc * .165
	}
	wet := step.kind == "splash" && f > .72
	if wet {
		z = -.38
	} else {
		d := .32 - .13*arc
		world{p: v.p}.poly(hue("#694c32").Alpha(.20-.12*arc), v.at(pos-d, -d, .06), v.at(pos+d, -d, .06), v.at(pos+d, d, .06), v.at(pos-d, d, .06))
	}
	size := min(float32(1.24), max(float32(1), 128/v.s))
	avatar := v.local(pos, 0, z, size)
	if wet {
		p.Clip(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: v.at(pos, 0, -.16).y - r.Y}, 0, func() { avatar.buddy(false, false, true, 0) })
		v.center(pos, .24, -.06, .87, .28, .046, hue("#a4ecf8"))
		for _, m := range []float32{-1, 1} {
			v.center(pos+m*.41, .21, .12, .09, .08, .15, white)
		}
	} else {
		avatar.buddy(a.won, step.kind == "jump" && arc > .91, false, arc)
	}
	if a.won {
		for i := 0; i < 11; i++ {
			u := float64(i) * 2.4
			v.center(pos+float32(math.Cos(u))*.78, 0, .74+float32(math.Sin(u))*.56, .056, .055, .068, []ui.Color{white, hue("#ffbe3c"), hue("#ff828d")}[i%3])
		}
	}
	speech := step.speech
	if a.won && speech == "" {
		speech = "好甜！我们做到了！"
	} else if wet {
		speech = "扑通！"
	} else if speech == "" && !a.playing {
		if a.feedback != "" {
			speech = "再试一次吧！"
		} else if g.Classic {
			speech = "选一块代码，让我试试！"
		} else if g.Stop == 0 {
			speech = "我想吃那颗草莓！"
		} else {
			speech = "准备好了！"
		}
	}
	if speech != "" {
		bubble(p, r, avatar.x, avatar.y-avatar.s*1.21-44, speech)
	}
}
