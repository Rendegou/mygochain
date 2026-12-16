package main

import (
	"math"

	"github.com/egoist/mygo/ui"
)

type earthVoxel struct {
	pos vec3
	col ui.Color
}

type starDot struct {
	rx, ry float32
	size   float32
	phase  float64
	tint   ui.Color
}

var starField []starDot

func init() {
	buildStarField()
}

func buildStarField() {
	seed := uint64(0x9e3779b97f4a7c15)
	next := func() float64 {
		seed ^= seed >> 12
		seed ^= seed << 25
		seed ^= seed >> 27
		return float64((seed*0x2545F4914F6CDD1D)>>11) / (1 << 53)
	}
	tints := []ui.Color{
		ui.Hex("#ffffff"), ui.Hex("#bae6fd"), ui.Hex("#fef08a"), ui.Hex("#c4b5fd"),
	}
	for i := 0; i < 76; i++ {
		starField = append(starField, starDot{
			rx:    float32(next()),
			ry:    float32(next()),
			size:  float32(1.2 + next()*2.1),
			phase: next() * math.Pi * 2,
			tint:  tints[i%len(tints)],
		})
	}
}

func drawOrbitalRing(p *ui.Painter, c cam3D, radius float64, frontHalf, gold, alert bool) {
	col := colCyan.Alpha(0.34)
	if alert {
		col = colCrimson.Alpha(0.50)
	} else if gold {
		col = colAmber.Alpha(0.55)
	}
	const steps = 48
	pts := make([][2]float32, 0, steps/2+2)
	for i := 0; i <= steps; i++ {
		ang := float64(i) * 2 * math.Pi / steps
		pos := vec3{x: radius * math.Cos(ang), y: 0, z: radius * math.Sin(ang)}
		pt, z := c.projectWorld(pos)
		isFront := z >= 0
		if isFront == frontHalf {
			pts = append(pts, [2]float32{pt.x, pt.y})
		} else if len(pts) > 1 {
			p.StrokePolyline(pts, 1.6, col)
			pts = pts[:0]
		} else {
			pts = pts[:0]
		}
	}
	if len(pts) > 1 {
		p.StrokePolyline(pts, 1.6, col)
	}
}

func drawLaserBeam(p *ui.Painter, x0, y0, x1, y1 float32, col ui.Color, overdrive bool) {
	dx, dy := float64(x1-x0), float64(y1-y0)
	dist := math.Hypot(dx, dy)
	if dist < 1 {
		return
	}
	nx, ny := float32(-dy/dist), float32(dx/dist)
	drawQuad := func(halfW float32, c ui.Color) {
		fillPoly(p, c,
			pt2{x0 + nx*halfW, y0 + ny*halfW},
			pt2{x1 + nx*halfW, y1 + ny*halfW},
			pt2{x1 - nx*halfW, y1 - ny*halfW},
			pt2{x0 - nx*halfW, y0 - ny*halfW},
		)
	}
	outer := float32(5.2)
	if overdrive {
		outer = 7.6
	}
	drawQuad(outer, col.Alpha(0.24))
	drawQuad(outer*0.46, col.Alpha(0.85))
	drawQuad(1.15, ui.Hex("#ffffff"))
	p.Fill(ui.Rect{X: x0 - 6, Y: y0 - 6, W: 12, H: 12}, col.Alpha(0.55), 6)
	p.Fill(ui.Rect{X: x1 - 11, Y: y1 - 11, W: 22, H: 22}, col.Alpha(0.45), 11)
	p.Fill(ui.Rect{X: x1 - 4.5, Y: y1 - 4.5, W: 9, H: 9}, ui.Hex("#ffffff"), 4.5)
}

func drawVoxelExplosion(p *ui.Painter, cx, cy, t float32, col ui.Color) {
	ringR := 10 + t*34
	p.Stroke(ui.Rect{X: cx - ringR, Y: cy - ringR, W: ringR * 2, H: ringR * 2}, col.Alpha(1-t), ringR, 2.5)
	for k := 0; k < 8; k++ {
		ang := float64(k) * math.Pi / 4.0
		dist := float32(6 + t*28)
		px := cx + float32(math.Cos(ang))*dist
		py := cy + float32(math.Sin(ang))*dist
		sz := float32(7 * (1 - t*0.65))
		c := col
		if k%2 == 0 {
			c = colAmber
		}
		p.Fill(ui.Rect{X: px - sz/2, Y: py - sz/2, W: sz, H: sz}, c.Alpha(1-t*0.85), 1.5)
	}
}

func drawBossDreadnought(p *ui.Painter, x, y, s float32, t float64) {
	mv := miniVoxel{p: p, x: x, y: y + float32(math.Sin(t*2.4)*4), s: s}
	dark := ui.Hex("#20182e")
	red := ui.Hex("#f43f5e")
	glow := ui.Hex("#fb7185")
	mv.center(0, 0, 0, 1.8, 1.5, .75, dark)
	mv.center(0, 0, .75, 1.1, .95, .48, ui.Hex("#351d47"))
	mv.center(0, .76, .22, .52, .12, .42, red)
	mv.center(0, .82, .30, .26, .08, .22, ui.Hex("#fff1f2"))
	for _, side := range []float32{-1.05, 1.05} {
		mv.center(side, 0, .12, .42, 1.25, .36, ui.Hex("#3a2042"))
		mv.center(side, .62, .22, .22, .18, .18, glow)
	}
}
