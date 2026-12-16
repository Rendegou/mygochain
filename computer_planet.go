package main

import (
	"fmt"
	"math"
	"sort"

	"github.com/egoist/mygo/ui"
)

var (
	siliconShell []earthVoxel
	busTraces    []earthVoxel
	voxelScratch []renderVoxel // reused per frame to keep 60fps rendering allocation-free
)

func init() {
	buildComputerPlanet()
}

func buildComputerPlanet() {
	// Chunky, ultra-clean R=3.85 3D Voxel Silicon Computer Planet (~130 shell cubes, ~65 visible front cubes = silky 60fps!)
	const R = 3.85
	for ix := -4; ix <= 4; ix++ {
		for iy := -4; iy <= 4; iy++ {
			for iz := -4; iz <= 4; iz++ {
				p := vec3{float64(ix), float64(iy), float64(iz)}
				d := p.len()
				if d < 2.95 || d > R {
					continue
				}
				var col ui.Color
				switch {
				case iy >= 3 && ix*ix+iz*iz <= 4:
					// North Pole Golden Socket-AM5 CPU Die Platform
					col = ui.Hex("#d9a326")
				case iy == 0 && ((ix+iz)%2 == 0):
					// Equatorial Electric-Cyan Data Bus Ring
					col = ui.Hex("#1aa7c4")
				case (ix == 0 || iz == 0) && iy >= -2 && iy <= 2:
					// Golden Copper Address Bus Meridians
					col = ui.Hex("#bf8c22")
				default:
					// Deep PCB Silicon Emerald-Obsidian Crust
					if (ix+iy+iz)&1 == 0 {
						col = ui.Hex("#0f2636")
					} else {
						col = ui.Hex("#16354a")
					}
				}
				siliconShell = append(siliconShell, earthVoxel{pos: p, col: col})
			}
		}
	}

	// 4 Iconic Raised Silicon Heatsink Modules protruding on cardinal axes
	landmarks := []struct {
		pos vec3
		col ui.Color
	}{
		{vec3{4.05, 0.5, 0}, colCyan},
		{vec3{-4.05, 0.5, 0}, colEmerald},
		{vec3{0, -0.5, 4.05}, colAmber},
		{vec3{0, 0.5, -4.05}, colViolet},
	}
	for _, lm := range landmarks {
		busTraces = append(busTraces, earthVoxel{pos: lm.pos, col: lm.col})
	}
	voxelScratch = make([]renderVoxel, 0, 128)
}

type InteractivePlanetState struct {
	TimeSec    float64
	Yaw        float64
	Pitch      float64
	Sim        *SimWorld
	HoverSlot  int
	HoverEnemy int
	GuideText  string
}

func drawComputerPlanetBattle(p *ui.Painter, r ui.Rect, s InteractivePlanetState) {
	sw := s.Sim

	// 1. Deep Orbital Space Backdrop + Soft Silicon Core Halo
	p.FillGradient(r, ui.LinearGradient{
		From:  ui.Hex("#050912"),
		To:    ui.Hex("#0c1528"),
		Angle: 150,
	}, 0)
	p.FillRadialGradient(r, ui.RadialGradient{
		Center: ui.Point{X: 0.50, Y: 0.53},
		Radius: min(r.W, r.H) * 0.50,
		Oklab:  true,
		Stops: []ui.GradientStop{
			{Color: ui.Hex("#0d4a60").Alpha(0.38), At: 0},
			{Color: ui.Hex("#071f36").Alpha(0.14), At: 0.56},
			{Color: ui.Transparent, At: 1},
		},
	}, 0)

	// Lightweight Crisp Starfield (44 stars for clean depth & 60fps speed)
	for i := 0; i < min(44, len(starField)); i++ {
		st := starField[i]
		tw := 0.35 + 0.65*float32(0.5+0.5*math.Sin(s.TimeSec*1.6+st.phase))
		p.Fill(ui.Rect{X: r.X + st.rx*r.W, Y: r.Y + st.ry*r.H, W: st.size, H: st.size}, st.tint.Alpha(tw), st.size/2)
	}

	shakeX, shakeY := float32(0), float32(0)
	if sw.ScreenShake > 0 {
		shakeX = float32(math.Sin(s.TimeSec*62) * sw.ScreenShake * 4.5)
		shakeY = float32(math.Cos(s.TimeSec*71) * sw.ScreenShake * 3.0)
	}

	unit := float64(min(r.W, r.H)) / 16.4
	cam := cam3D{
		p:          p,
		cx:         r.X + r.W*0.50 + shakeX,
		cy:         r.Y + r.H*0.54 + shakeY,
		scale:      unit,
		persp:      38,
		sun:        vec3{-0.52, 0.58, 0.63}.norm(),
		worldRotY:  s.Yaw,
		worldTiltX: s.Pitch,
	}

	gcFreeze := sw.GCFreezeTimer > 0
	shieldOn := sw.ShieldActive > 0

	// 2. Back half of Orbital Bus Ring (radius 6.4)
	drawOrbitalRing(p, cam, 6.4, false, sw.L1BoostActive > 0, gcFreeze)

	// 3. Back-Hemisphere-Culled 3D Voxels (only ~65 visible cubes drawn -> silky 60fps!)
	voxels := voxelScratch[:0]
	heapRatio := sw.HeapUsage / 100.0
	for i, sv := range siliconShell {
		vz := cam.toView(sv.pos).z
		if vz < -0.65 {
			continue // Back-hemisphere cull: hidden behind planet core!
		}
		col := sv.col
		if sv.pos.y <= -2 && float64(i%5)/5.0 < heapRatio {
			if gcFreeze {
				col = colCrimson
			} else if heapRatio > 0.55 {
				col = colAmber
			}
		}
		voxels = append(voxels, renderVoxel{pos: sv.pos, hx: 0.52, hy: 0.52, hz: 0.52, col: col, z: vz})
	}
	for _, lm := range busTraces {
		vz := cam.toView(lm.pos).z
		if vz < -0.8 {
			continue
		}
		col := lm.col
		if gcFreeze {
			col = colCrimson
		}
		voxels = append(voxels, renderVoxel{pos: lm.pos, hx: 0.36, hy: 0.52, hz: 0.36, col: col, z: vz})
	}

	// 6 Clean Wide-Spaced Orbital Hardpoint Platforms (radius 6.4, 60° apart)
	for i := 0; i < len(sw.Slots); i++ {
		ang := float64(i)*math.Pi/3.0 + 0.32
		pos := vec3{x: 6.4 * math.Cos(ang), y: 0, z: 6.4 * math.Sin(ang)}
		screenPt, vz := cam.projectWorld(pos)
		sw.SlotScreenPos[i] = screenPt

		ts := &sw.Slots[i]
		selected := sw.SelectedSlot == i
		hovered := s.HoverSlot == i

		if ts.Kind == TurretEmpty {
			padCol := ui.Hex("#1e2f4d")
			if hovered || selected {
				padCol = colCyan
			}
			voxels = append(voxels, renderVoxel{pos: pos, hx: 0.42, hy: 0.14, hz: 0.42, col: padCol, z: vz})
		} else {
			sp := specOf(ts.Kind)
			lv := ts.Level(sw.KernelGold)
			baseCol := ui.Hex("#263b59")
			coreCol := sp.Color
			if lv == 3 {
				baseCol = ui.Hex("#6b4f18")
				coreCol = colAmber
			}
			if gcFreeze && !(ts.Kind == TurretPool && ts.Tune1) && lv < 3 {
				coreCol = colCrimson
			}
			sz := 0.42 + float64(lv)*0.06
			recY := ts.Recoil * 0.20
			voxels = append(voxels,
				renderVoxel{pos: pos, hx: sz, hy: 0.26, hz: sz, col: baseCol, z: vz},
				renderVoxel{pos: pos.add(vec3{0, 0.42 + recY, 0}), hx: sz * 0.60, hy: sz * 0.52, hz: sz * 0.60, col: coreCol, z: vz + 0.05},
			)
		}
	}

	sort.Slice(voxels, func(i, j int) bool { return voxels[i].z < voxels[j].z })
	for _, v := range voxels {
		cam.drawCube3D(v.pos, v.hx, v.hy, v.hz, v.col, false, 0)
	}
	voxelScratch = voxels[:0]

	// 4. Planetary Shield Rim & Front Orbital Ring
	shieldR := float32(4.65 * unit)
	shieldCol := colCyan.Alpha(0.24)
	if gcFreeze {
		shieldCol = colCrimson.Alpha(0.55)
	} else if shieldOn {
		shieldCol = colCyan.Alpha(0.78)
		p.Fill(ui.Rect{X: cam.cx - shieldR, Y: cam.cy - shieldR, W: shieldR * 2, H: shieldR * 2}, colCyan.Alpha(0.10), shieldR)
	} else if sw.L1BoostActive > 0 {
		shieldCol = colAmber.Alpha(0.55)
	}
	p.Stroke(ui.Rect{X: cam.cx - shieldR, Y: cam.cy - shieldR, W: shieldR * 2, H: shieldR * 2}, shieldCol, shieldR, 2.0)
	drawOrbitalRing(p, cam, 6.4, true, sw.L1BoostActive > 0, gcFreeze)

	// 5. 3D Voxel Gopher CPU Commander atop North Socket Citadel
	gopherScale := float32(unit * 1.85)
	gopherY := cam.cy - float32(3.92*unit)
	sw.GopherPt = pt2{cam.cx, gopherY - gopherScale*0.55}
	gopherBob := float32(math.Sin(s.TimeSec * 3.8))
	miniVoxel{p: p, x: cam.cx, y: gopherY, s: gopherScale}.drawCommanderGopher(
		sw.Victory || sw.L1BoostActive > 0,
		gcFreeze || sw.CoreHP < 35 || sw.GameOver,
		len(sw.KernelGold) > 0,
		gopherBob,
	)

	// 6. Clean Clickable Slot Markers (unobtrusive, pulsing on selected slot!)
	for i := 0; i < len(sw.Slots); i++ {
		pt := sw.SlotScreenPos[i]
		ts := &sw.Slots[i]
		selected := sw.SelectedSlot == i
		hovered := s.HoverSlot == i
		if selected {
			pulse := float32(20 + 3.5*math.Sin(s.TimeSec*5.2))
			p.Stroke(ui.Rect{X: pt.x - pulse, Y: pt.y - pulse, W: pulse * 2, H: pulse * 2}, colAmber.Alpha(0.9), pulse, 2.2)
		} else if hovered {
			p.Stroke(ui.Rect{X: pt.x - 19, Y: pt.y - 19, W: 38, H: 38}, colCyan.Alpha(0.8), 19, 1.8)
		}
		if ts.Kind == TurretEmpty {
			if selected || hovered {
				drawMiniTag(p, pt.x, pt.y+22, fmt.Sprintf("槽位 %d · 点击建造", i+1), colCyanSoft, colCyan, colCyanEdge)
			} else {
				p.Fill(ui.Rect{X: pt.x - 8, Y: pt.y - 8, W: 16, H: 16}, colPanel.Alpha(0.85), 8)
				p.Stroke(ui.Rect{X: pt.x - 8, Y: pt.y - 8, W: 16, H: 16}, colCyan.Alpha(0.6), 8, 1.1)
				p.Text(pt.x-4, pt.y-7, "+", 12, colCyan)
			}
		} else {
			sp := specOf(ts.Kind)
			lv := ts.Level(sw.KernelGold)
			lbl := fmt.Sprintf("Lv.%d", lv)
			bg, fg, edge := colPanel.Alpha(0.9), sp.Color, colBorderHi
			if lv == 3 {
				lbl = "GOLD"
				bg, fg, edge = colAmberSoft.Alpha(0.95), colAmber, colAmber
			}
			if ts.Jammed {
				lbl = "JAM!"
				bg, fg, edge = colCrimsonSoft.Alpha(0.95), colCrimson, colCrimson
			}
			drawMiniTag(p, pt.x, pt.y+20, lbl, bg, fg, edge)
		}
	}

	// 7. Invading Alien Ships (Clickable to Zap!)
	for _, e := range sw.Enemies {
		// Map logical distance (12.8 -> 5.7) smoothly onto visual orbit (9.6 -> 4.4)
		visDist := 4.4 + (e.Dist-5.7)*(5.2/7.1)
		ex := cam.cx + float32(math.Cos(e.Angle)*visDist*unit*1.12)
		ey := cam.cy + float32(math.Sin(e.Angle)*visDist*unit*0.74) + float32(e.Elevation*unit*0.55)
		ex = max(r.X+30, min(r.X+r.W-30, ex))
		ey = max(r.Y+54, min(r.Y+r.H-48, ey))
		e.ScreenPos = pt2{ex, ey}

		shipSz := float32(unit * 0.62)
		switch e.Kind {
		case EnemyBoss:
			drawBossDreadnought(p, ex, ey, shipSz*1.55, s.TimeSec)
		case EnemyJuggernaut:
			drawJuggernautVoxel(p, ex, ey, shipSz*1.15, s.TimeSec)
		default:
			drawTypedAlien(p, ex, ey, shipSz, e.Kind, e.ID, s.TimeSec, e.HitFlash > 0)
		}

		if e.Priority || s.HoverEnemy == e.ID {
			rad := e.HitRadius + 4
			p.Stroke(ui.Rect{X: ex - rad, Y: ey - rad, W: rad * 2, H: rad * 2}, colCrimson.Alpha(0.9), rad, 1.8)
		}
		barW := float32(32)
		if e.Kind == EnemyBoss {
			barW = 58
		}
		hpFrac := float32(max(0, e.HP/e.MaxHP))
		bx, by := ex-barW/2, ey-e.HitRadius-5
		p.Fill(ui.Rect{X: bx, Y: by, W: barW, H: 4}, colSpaceBg.Alpha(0.85), 2)
		if hpFrac > 0 {
			hpCol := colCrimson
			if hpFrac > 0.55 {
				hpCol = colAmber
			}
			p.Fill(ui.Rect{X: bx, Y: by, W: max(2, barW*hpFrac), H: 4}, hpCol, 2)
		}
	}

	// 8. Real-Time Laser Beams, Explosions & Floating Popups
	for _, b := range sw.Beams {
		alpha := float32(b.TTL / b.Max)
		drawLaserBeam(p, b.From.x, b.From.y, b.To.x, b.To.y, b.Color.Alpha(alpha), b.Overdrive)
	}
	for _, ex := range sw.Explosions {
		t := float32(1 - ex.TTL/ex.Max)
		drawVoxelExplosion(p, ex.Pos.x, ex.Pos.y, t, ex.Color)
	}
	for _, pp := range sw.Popups {
		alpha := float32(min(1, pp.TTL/pp.Max*1.5))
		p.Text(pp.Pos.x-16, pp.Pos.y, pp.Text, 12, pp.Color.Alpha(alpha))
	}

	// 9. Single Clear Top-of-Canvas Action Guide / Alert Pill (ZERO clutter!)
	if gcFreeze {
		p.Stroke(r, colCrimson.Alpha(0.85), 0, 3.2)
		drawMiniTag(p, r.X+r.W/2, r.Y+26, fmt.Sprintf("GC STW 冻结 %.1fs · 点击下方「并发 GC」立刻恢复炮台！", sw.GCFreezeTimer), colCrimsonSoft.Alpha(0.96), colCrimson, colCrimson)
	} else if sw.StatusFlashTTL > 0 && sw.StatusFlash != "" {
		drawMiniTag(p, r.X+r.W/2, r.Y+26, sw.StatusFlash, colPanel.Alpha(0.92), colAmber, colAmberEdge)
	} else if s.GuideText != "" {
		drawMiniTag(p, r.X+r.W/2, r.Y+26, s.GuideText, colCyanSoft.Alpha(0.92), colCyan, colCyanEdge)
	}
}

func drawTypedAlien(p *ui.Painter, x, y, s float32, kind EnemyKind, id int, t float64, flash bool) {
	mv := miniVoxel{p: p, x: x, y: y + float32(math.Sin(t*4.2+float64(id))*2.5), s: s}
	hull, core := ui.Hex("#472047"), colCrimson
	switch kind {
	case EnemyDDoS:
		hull, core = ui.Hex("#1f3a52"), colCyan
	case EnemyBomber:
		hull, core = ui.Hex("#5c2618"), ui.Hex("#fb923c")
	case EnemyGhost:
		hull, core = ui.Hex("#2e1e54"), colViolet
	case EnemyDisruptor:
		hull, core = ui.Hex("#543f14"), colAmber
	}
	if flash {
		hull, core = ui.Hex("#ffffff"), ui.Hex("#ffffff")
	}
	mv.center(0, 0, 0, 1.32, 1.12, .28, hull)
	mv.center(0, 0, .28, .72, .64, .34, core)
	mv.center(-.52, 0, -.06, .22, .22, .12, core)
	mv.center(.52, 0, -.06, .22, .22, .12, core)
}

func drawJuggernautVoxel(p *ui.Painter, x, y, s float32, t float64) {
	mv := miniVoxel{p: p, x: x, y: y + float32(math.Sin(t*2.8)*2.5), s: s}
	mv.center(0, 0, 0, 1.45, 1.25, .62, ui.Hex("#364154"))
	mv.center(0, 0, .62, .92, .82, .35, ui.Hex("#52627a"))
	mv.center(0, .64, .22, .42, .12, .26, colCrimson)
}

func drawMiniTag(p *ui.Painter, cx, cy float32, text string, bg, fg, edge ui.Color) {
	w, h := p.MeasureText(600, ui.Span{Text: text, Size: 11.5})
	box := ui.Rect{X: cx - w/2 - 9, Y: cy - h/2 - 4, W: w + 18, H: h + 8}
	p.Fill(box, bg, 7)
	p.Stroke(box, edge, 7, 1.1)
	p.Text(box.X+9, box.Y+4, text, 11.5, fg)
}

func (sw *SimWorld) HitTestEnemy(x, y float32) int {
	for _, e := range sw.Enemies {
		dx, dy := float64(x-e.ScreenPos.x), float64(y-e.ScreenPos.y)
		if math.Hypot(dx, dy) <= float64(e.HitRadius+10) {
			return e.ID
		}
	}
	return 0
}

func (sw *SimWorld) HitTestSlot(x, y float32) int {
	best := -1
	bestD := 34.0
	for i := 0; i < len(sw.Slots); i++ {
		dx, dy := float64(x-sw.SlotScreenPos[i].x), float64(y-sw.SlotScreenPos[i].y)
		if d := math.Hypot(dx, dy); d < bestD {
			bestD = d
			best = i
		}
	}
	return best
}
