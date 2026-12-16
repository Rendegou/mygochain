package main

import (
	"math"
	"sort"

	"github.com/egoist/mygo/ui"
)

// Deep Space Systems Tactical Palette (dark obsidian deck + high-contrast semantic hardware colors)
var (
	colSpaceBg     = ui.Hex("#070b14")
	colDeckBg      = ui.Hex("#0c1220")
	colPanel       = ui.Hex("#11192b")
	colPanelAlt    = ui.Hex("#162138")
	colCodeBg      = ui.Hex("#090e1a")
	colBorder      = ui.Hex("#233252")
	colBorderHi    = ui.Hex("#36507d")
	colText        = ui.Hex("#edf2fa")
	colSub         = ui.Hex("#94a7c6")
	colMuted       = ui.Hex("#5e7294")
	colCyan        = ui.Hex("#22d3ee")
	colCyanSoft    = ui.Hex("#102c3d")
	colCyanEdge    = ui.Hex("#1e627a")
	colEmerald     = ui.Hex("#34d399")
	colEmeraldSoft = ui.Hex("#0e2e26")
	colEmeraldEdge = ui.Hex("#1d6b54")
	colAmber       = ui.Hex("#fbbf24")
	colAmberSoft   = ui.Hex("#33260d")
	colAmberEdge   = ui.Hex("#7c5815")
	colCrimson     = ui.Hex("#fb7185")
	colCrimsonSoft = ui.Hex("#38121f")
	colCrimsonEdge = ui.Hex("#882840")
	colViolet      = ui.Hex("#a78bfa")
	colVioletSoft  = ui.Hex("#231942")
	colVioletEdge  = ui.Hex("#563e96")
)

type vec3 struct{ x, y, z float64 }

func (v vec3) add(o vec3) vec3      { return vec3{v.x + o.x, v.y + o.y, v.z + o.z} }
func (v vec3) sub(o vec3) vec3      { return vec3{v.x - o.x, v.y - o.y, v.z - o.z} }
func (v vec3) scale(s float64) vec3 { return vec3{v.x * s, v.y * s, v.z * s} }
func (v vec3) dot(o vec3) float64   { return v.x*o.x + v.y*o.y + v.z*o.z }
func (v vec3) len() float64         { return math.Sqrt(v.x*v.x + v.y*v.y + v.z*v.z) }
func (v vec3) norm() vec3 {
	l := v.len()
	if l == 0 {
		return vec3{}
	}
	return vec3{v.x / l, v.y / l, v.z / l}
}

func (v vec3) rotY(a float64) vec3 {
	c, s := math.Cos(a), math.Sin(a)
	return vec3{v.x*c + v.z*s, v.y, -v.x*s + v.z*c}
}

func (v vec3) rotX(a float64) vec3 {
	c, s := math.Cos(a), math.Sin(a)
	return vec3{v.x, v.y*c - v.z*s, v.y*s + v.z*c}
}

type pt2 struct{ x, y float32 }

type cam3D struct {
	p          *ui.Painter
	cx, cy     float32
	scale      float64
	persp      float64
	sun        vec3
	worldRotY  float64
	worldTiltX float64
}

func (c cam3D) toView(v vec3) vec3 {
	return v.rotY(c.worldRotY).rotX(c.worldTiltX)
}

func (c cam3D) projectView(v vec3) pt2 {
	// Mild perspective for volumetric presence without warping chunky voxels
	f := c.persp / (c.persp - v.z)
	return pt2{
		x: c.cx + float32(v.x*c.scale*f),
		y: c.cy - float32(v.y*c.scale*f),
	}
}

func (c cam3D) projectWorld(v vec3) (pt2, float64) {
	vv := c.toView(v)
	return c.projectView(vv), vv.z
}

func fillPoly(p *ui.Painter, col ui.Color, pts ...pt2) {
	if len(pts) < 3 {
		return
	}
	path := new(ui.Path).MoveTo(pts[0].x, pts[0].y)
	for _, pt := range pts[1:] {
		path.LineTo(pt.x, pt.y)
	}
	p.FillPath(path.Close(), col)
}

type cubeFace struct {
	verts  [4]vec3
	normal vec3
}

var unitFaces = [6]cubeFace{
	// +X right
	{verts: [4]vec3{{1, -1, -1}, {1, 1, -1}, {1, 1, 1}, {1, -1, 1}}, normal: vec3{1, 0, 0}},
	// -X left
	{verts: [4]vec3{{-1, -1, 1}, {-1, 1, 1}, {-1, 1, -1}, {-1, -1, -1}}, normal: vec3{-1, 0, 0}},
	// +Y top
	{verts: [4]vec3{{-1, 1, 1}, {1, 1, 1}, {1, 1, -1}, {-1, 1, -1}}, normal: vec3{0, 1, 0}},
	// -Y bottom
	{verts: [4]vec3{{-1, -1, -1}, {1, -1, -1}, {1, -1, 1}, {-1, -1, 1}}, normal: vec3{0, -1, 0}},
	// +Z front
	{verts: [4]vec3{{-1, -1, 1}, {1, -1, 1}, {1, 1, 1}, {-1, 1, 1}}, normal: vec3{0, 0, 1}},
	// -Z back
	{verts: [4]vec3{{1, -1, -1}, {-1, -1, -1}, {-1, 1, -1}, {1, 1, -1}}, normal: vec3{0, 0, -1}},
}

// drawCube3D renders a shaded 3D voxel box centered at worldPos with half-extents (hx, hy, hz).
// If fixedView is true, worldPos is already in camera view space (used for front-facing Gopher/UFOs).
func (c cam3D) drawCube3D(pos vec3, hx, hy, hz float64, base ui.Color, fixedView bool, localRotY float64) {
	shadowTint := ui.Hex("#071124")
	hiTint := ui.Hex("#ffffff")

	for _, f := range unitFaces {
		n := f.normal
		if localRotY != 0 {
			n = n.rotY(localRotY)
		}
		if !fixedView {
			n = c.toView(n)
		}
		// Back-face cull in view space (camera looks from +Z toward origin)
		if n.z <= 0.01 {
			continue
		}
		var pts [4]pt2
		for i, u := range f.verts {
			corner := vec3{u.x * hx, u.y * hy, u.z * hz}
			if localRotY != 0 {
				corner = corner.rotY(localRotY)
			}
			wp := pos.add(corner)
			if !fixedView {
				wp = c.toView(wp)
			}
			pts[i] = c.projectView(wp)
		}
		// Lambertian directional lighting
		lit := n.dot(c.sun)
		col := base
		if lit > 0.25 {
			col = base.Mix(hiTint, float32((lit-0.25)*0.28))
		} else {
			dark := (0.25 - lit) * 0.55
			if dark > 0.65 {
				dark = 0.65
			}
			col = base.Mix(shadowTint, float32(dark))
		}
		fillPoly(c.p, col, pts[0], pts[1], pts[2], pts[3])
	}
}

type renderVoxel struct {
	pos        vec3
	hx, hy, hz float64
	col        ui.Color
	z          float64
	fixedView  bool
	localRotY  float64
}

func drawSortedVoxels(c cam3D, list []renderVoxel) {
	for i := range list {
		if list[i].fixedView {
			list[i].z = list[i].pos.z
		} else {
			list[i].z = c.toView(list[i].pos).z
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].z < list[j].z })
	for _, v := range list {
		c.drawCube3D(v.pos, v.hx, v.hy, v.hz, v.col, v.fixedView, v.localRotY)
	}
}

// Oblique local voxel painter for the iconic Space Commander Gopher (crisp front-3/4 view!).
type miniVoxel struct {
	p       *ui.Painter
	x, y, s float32
}

func (v miniVoxel) at(x, y, z float32) pt2 {
	return pt2{v.x + v.s*(x-.44*y), v.y + v.s*(.18*x+.38*y-z)}
}

func (v miniVoxel) box(x, y, z, w, d, h float32, col ui.Color) {
	f := func(i, j, k float32) pt2 { return v.at(x+i*w, y+j*d, z+k*h) }
	fillPoly(v.p, col.Mix(ui.Hex("#182c48"), .16), f(0, 1, 0), f(1, 1, 0), f(1, 1, 1), f(0, 1, 1))
	fillPoly(v.p, col.Mix(ui.Hex("#0d1d33"), .36), f(1, 0, 0), f(1, 1, 0), f(1, 1, 1), f(1, 0, 1))
	fillPoly(v.p, col, f(0, 0, 1), f(1, 0, 1), f(1, 1, 1), f(0, 1, 1))
}

func (v miniVoxel) center(x, y, z, w, d, h float32, c ui.Color) {
	v.box(x-w/2, y-d/2, z, w, d, h, c)
}

// drawCommanderGopher draws the beloved blue voxel Gopher equipped with an orbital tactical visor!
func (v miniVoxel) drawCommanderGopher(happy, alarmed, gold bool, bob float32) {
	blue := ui.Hex("#67d2eb")
	if gold {
		blue = ui.Hex("#7ce6ff")
	}
	belly := ui.Hex("#fff7df")
	white := ui.Hex("#ffffff")
	ink := ui.Hex("#152438")
	pink := ui.Hex("#ff95a3")
	visor := colCyan
	if alarmed {
		visor = colCrimson
	} else if gold {
		visor = colAmber
	}

	// Command Citadel Pedestal under Gopher's feet
	v.center(0, 0, -.16, 1.35, 1.05, .14, ui.Hex("#263854"))
	v.center(0, 0, -.02, 1.15, .88, .05, visor.Alpha(.85))

	// Boots / Feet
	for _, x := range []float32{-1, 1} {
		v.center(.205*x, .08, .02+.02*bob, .22, .30, .10, ui.Hex("#ffcb94"))
	}
	// Chunky Body
	v.center(0, 0, .12, .70, .52, .74, blue)
	v.center(0, 0, .20, .79, .57, .68, blue)
	v.center(0, 0, .86, .68, .49, .08, ui.Hex("#82e2f7"))
	// Cream Belly
	v.box(-.22, .285, .17, .44, .025, .28, belly)
	v.box(-.15, .288, .45, .30, .022, .055, belly)
	// Ears + Space Antenna on right ear
	for _, x := range []float32{-1, 1} {
		v.center(.31*x, -.02, .85, .17, .16, .19, blue)
		v.center(.31*x, .062, .90, .09, .028, .09, pink)
	}
	v.center(.34, -.02, 1.04, .045, .045, .22, ui.Hex("#94a7c6"))
	v.center(.34, -.02, 1.25, .10, .10, .10, visor)

	// Eyes
	for _, x := range []float32{-1, 1} {
		eye := x*.185 + .018
		v.center(eye, .295, .57, .27, .088, .23, white)
		v.center(eye, .294, .54, .21, .09, .29, white)
		if happy {
			v.center(eye, .348, .67, .10, .016, .034, ink)
			for _, dir := range []float32{-1, 1} {
				v.center(eye+dir*.055, .348, .635, .03, .016, .048, ink)
			}
		} else {
			v.center(eye+.02, .348, .61, .115, .02, .14, ink)
			v.center(eye+.008, .36, .68, .04, .01, .04, white)
		}
		v.center(.27*x, .298, .49, .10, .02, .045, pink)
	}
	// Translucent Orbital Tactical Visor strip across forehead/eyes
	v.center(.018, .365, .74, .68, .045, .075, visor.Alpha(.9))
	// Snout, Nose & Iconic Two Buck Teeth
	v.center(.018, .325, .445, .26, .10, .12, ui.Hex("#ffcf9f"))
	v.center(.018, .38, .52, .115, .042, .065, ink)
	v.center(.018, .385, .37, .145, .024, .09, ink)
	for _, side := range []float32{-1, 1} {
		v.center(.018+side*.034, .41, .378, .06, .026, .086, white)
	}
	// Arms (raised when happy/firing!)
	armLift := float32(0)
	if happy {
		armLift = .14
	}
	v.center(-.41, .14, .26+armLift, .12, .14, .18, blue)
	v.center(.42, .12, .26+armLift+.03*bob, .12, .14, .16, blue)
	v.center(.43, .13, .23+armLift+.03*bob, .11, .12, .08, ui.Hex("#ffcf9f"))
}

func drawLogoGopher(p *ui.Painter, r ui.Rect) {
	miniVoxel{p: p, x: r.X + r.W*.5, y: r.Y + r.H*.86, s: r.W * .68}.drawCommanderGopher(false, false, false, 0)
}
