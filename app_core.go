package main

import (
	"arcchain/internal/bench"
	"arcchain/internal/invasion"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

type CoreSave struct {
	BestWave     int                `json:"best_wave"`
	KernelGold   map[string]bool    `json:"kernel_gold"`
	KernelBestNs map[string]float64 `json:"kernel_best_ns"`
	KernelDrafts map[string]string  `json:"kernel_drafts"`
}

type GopherCoreApp struct {
	home   string
	engine *bench.Engine
	waves  []invasion.Wave
	sim    *SimWorld
	save   CoreSave

	// Interactive 3D Planet Camera (User-draggable + gentle orbital spin!)
	yaw        float64
	pitch      float64
	lastTick   time.Time
	startTime  time.Time
	staticTime float64 // deterministic override for screenshot tests
	hoverSlot  int
	hoverEnemy int
	wasDrag    bool

	// Optional Go Kernel Overclock Drawer state
	kernelOpen bool
	kernelKind TurretKind
	kernelCode string
	kernelVer  int
	kernelHint int
	compiling  bool
	benchChan  chan bench.Report
	lastReport *bench.Report
}

func openGopherCoreApp(home string) *GopherCoreApp {
	a := &GopherCoreApp{
		home:      home,
		engine:    bench.NewEngine(),
		waves:     invasion.AllWaves(),
		sim:       NewSimWorld(),
		yaw:       0.55,
		pitch:     0.30,
		lastTick:  time.Now(),
		startTime: time.Now(),
		hoverSlot: -1,
		save: CoreSave{
			KernelGold:   map[string]bool{},
			KernelBestNs: map[string]float64{},
			KernelDrafts: map[string]string{},
		},
	}
	if home != "" {
		if b, err := os.ReadFile(filepath.Join(home, "gopher_core_save.json")); err == nil {
			_ = json.Unmarshal(b, &a.save)
		}
	}
	if a.save.KernelGold == nil {
		a.save.KernelGold = map[string]bool{}
	}
	if a.save.KernelBestNs == nil {
		a.save.KernelBestNs = map[string]float64{}
	}
	if a.save.KernelDrafts == nil {
		a.save.KernelDrafts = map[string]string{}
	}
	a.syncSaveToSim()
	return a
}

func (a *GopherCoreApp) syncSaveToSim() {
	for _, sp := range TurretCatalog {
		key := fmt.Sprintf("t%d", sp.Kind)
		if a.save.KernelGold[key] {
			a.sim.KernelGold[sp.Kind] = true
		}
		if ns := a.save.KernelBestNs[key]; ns > 0 {
			a.sim.KernelBestNs[sp.Kind] = ns
		}
	}
}

func (a *GopherCoreApp) persist() {
	if a.home == "" {
		return
	}
	_ = os.MkdirAll(a.home, 0700)
	p := filepath.Join(a.home, "gopher_core_save.json")
	if b, err := json.MarshalIndent(a.save, "", "  "); err == nil {
		_ = os.WriteFile(p+".tmp", b, 0600)
		_ = os.Rename(p+".tmp", p)
	}
}

func (a *GopherCoreApp) restartRun() {
	a.sim = NewSimWorld()
	a.syncSaveToSim()
	a.kernelOpen = false
	a.lastReport = nil
}

func (a *GopherCoreApp) openKernelDrawer(kind TurretKind) {
	a.kernelOpen = true
	a.kernelKind = kind
	a.kernelHint = 0
	a.lastReport = nil
	a.sim.Paused = true
	w := kernelWaveFor(kind, a.waves)
	key := fmt.Sprintf("t%d", kind)
	if draft := a.save.KernelDrafts[key]; strings.TrimSpace(draft) != "" {
		a.kernelCode = strings.ReplaceAll(draft, "\t", "  ")
	} else {
		a.kernelCode = strings.ReplaceAll(w.Starter, "\t", "  ")
	}
	a.kernelVer++
}

func (a *GopherCoreApp) flashKernel() {
	if a.compiling {
		return
	}
	w := kernelWaveFor(a.kernelKind, a.waves)
	key := fmt.Sprintf("t%d", a.kernelKind)
	a.save.KernelDrafts[key] = a.kernelCode
	a.persist()
	code := a.kernelCode
	a.compiling = true
	ch := make(chan bench.Report, 1)
	a.benchChan = ch
	go func() {
		ch <- a.engine.Evaluate(code, w.Harness, w.SLA)
	}()
}

func (a *GopherCoreApp) pollAndTick(c *ui.Context) {
	now := time.Now()
	dt := now.Sub(a.lastTick).Seconds()
	a.lastTick = now

	if a.benchChan != nil {
		select {
		case rep := <-a.benchChan:
			a.benchChan = nil
			a.compiling = false
			a.lastReport = &rep
			key := fmt.Sprintf("t%d", a.kernelKind)
			if rep.Passed {
				if a.save.KernelBestNs[key] == 0 || (rep.NsPerOp > 0 && rep.NsPerOp < a.save.KernelBestNs[key]) {
					a.save.KernelBestNs[key] = rep.NsPerOp
					a.sim.KernelBestNs[a.kernelKind] = rep.NsPerOp
				}
				if rep.Tier == bench.TierGold {
					if !a.save.KernelGold[key] {
						a.save.KernelGold[key] = true
						a.sim.Credits += 180
					}
					a.sim.KernelGold[a.kernelKind] = true
					a.sim.flash("★ 内核烧录 GOLD 成功！该系炮台永久升级超频！")
				}
				a.persist()
			}
			c.Invalidate()
		default:
			c.After(50 * time.Millisecond)
		}
	}

	if a.staticTime == 0 {
		// Gentle idle auto-orbit when user isn't dragging
		if !a.wasDrag {
			a.yaw += dt * 0.22
		}
		a.sim.Tick(dt)
		if a.sim.WaveNum > a.save.BestWave {
			a.save.BestWave = a.sim.WaveNum
		}
	}
}

func iconBtn(c *ui.Context, id string, svg *ui.SVG, text string, bg, fg, edge ui.Color, h float32) ui.Element {
	e := ui.ButtonBase(c.Key(id)).Label(text).Height(h).PaddingX(10).Radius(8).Border(1.1, edge).Cursor(ui.CursorPointer).Center()
	if e.Hovered() {
		bg = bg.Mix(fg, .12)
	}
	return e.Background(bg).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
			if svg != nil {
				kubaiIcon(c, svg, 16)
			}
			if text != "" {
				ui.Text(c, text).FontSize(12.5).TextColor(fg).FontWeight(600)
			}
		})
	})
}

func (a *GopherCoreApp) view(c *ui.Context) {
	c.SetTheme(ui.DarkTheme())
	a.pollAndTick(c)
	_, h := c.Size()
	pad, gap := float32(12), float32(10)
	if h < 700 {
		pad, gap = 9, 7
	}
	ui.Column(c).Fill().Padding(pad).Gap(gap).Background(colSpaceBg).Children(func() {
		a.topTelemetryHUD(c)
		a.mainArena(c, pad, gap)
	})
}

func (a *GopherCoreApp) topTelemetryHUD(c *ui.Context) {
	sw := a.sim
	ui.Row(c).FillWidth().Height(44).AlignItems(ui.Center).Gap(8).Children(func() {
		ui.Box(c).Size(36, 36).Draw(drawLogoGopher)
		ui.Column(c).Gap(0).Children(func() {
			ui.Text(c, "GOPHER CORE").Font("Consolas").FontSize(15.5).TextColor(colText).Bold()
			ui.Text(c, "COMPUTER PLANET DEFENSE").Font("Consolas").FontSize(9.5).TextColor(colCyan).Bold()
		})
		ui.Box(c).Grow(1)

		// Live Hardware Gauges with Kubai Two-Tone SVG Icons!
		hpCol := colEmerald
		if sw.CoreHP < 60 {
			hpCol = colAmber
		}
		if sw.CoreHP < 30 {
			hpCol = colCrimson
		}
		hudPill(c, icoCpu, "CORE", fmt.Sprintf("%.0f%%", sw.CoreHP), hpCol)

		heapCol := colCyan
		heapVal := fmt.Sprintf("%.0f%%", sw.HeapUsage)
		if sw.GCFreezeTimer > 0 {
			heapCol = colCrimson
			heapVal = "STW!"
		} else if sw.HeapUsage > 70 {
			heapCol = colAmber
		}
		hudPill(c, icoHeap, "HEAP", heapVal, heapCol)

		l1Col := colEmerald
		if sw.L1HitRate < 65 {
			l1Col = colAmber
		}
		if sw.L1HitRate < 45 {
			l1Col = colCrimson
		}
		hudPill(c, icoCache, "L1", fmt.Sprintf("%.0f%%", sw.L1HitRate), l1Col)

		lkCol := colEmerald
		if sw.LockContention > 35 {
			lkCol = colAmber
		}
		if sw.LockContention > 60 {
			lkCol = colCrimson
		}
		hudPill(c, icoLock, "LOCK", fmt.Sprintf("%.0f%%", sw.LockContention), lkCol)
		hudPill(c, icoBolt, "算力", fmt.Sprintf("%d", sw.Credits), colAmber)

		ui.Box(c).Grow(1)

		// Wave & Gold Kernel Progress
		ui.Row(c).Height(34).PaddingX(10).Radius(8).Background(colPanel).Border(1, colBorder).AlignItems(ui.Center).Gap(8).Children(func() {
			kubaiIcon(c, icoPlanet, 16)
			ui.Text(c, fmt.Sprintf("W%d/10", sw.WaveNum)).Font("Consolas").FontSize(12.5).TextColor(colText).Bold()
			kubaiIcon(c, icoStar, 15)
			ui.Text(c, fmt.Sprintf("%d/6", len(sw.KernelGold))).Font("Consolas").FontSize(12).TextColor(colAmber).Bold()
		})

		if iconBtn(c, "restartBtn", icoTrash, "重开", colPanel, colSub, colBorder, 34).Clicked() {
			a.restartRun()
			c.Invalidate()
		}
	})
}

func hudPill(c *ui.Context, svg *ui.SVG, label, val string, col ui.Color) {
	ui.Row(c).Height(34).PaddingX(9).Radius(8).Background(colPanel).Border(1, colBorder).AlignItems(ui.Center).Gap(6).Children(func() {
		kubaiIcon(c, svg, 17)
		ui.Text(c, label).Font("Consolas").FontSize(10.5).TextColor(colMuted).Bold()
		ui.Text(c, val).Font("Consolas").FontSize(13).TextColor(col).Bold()
	})
}

func (a *GopherCoreApp) mainArena(c *ui.Context, pad, gap float32) {
	winW, _ := c.Size()
	sw := a.sim

	ui.Row(c).FillWidth().Grow(1).Gap(12).Children(func() {
		// LEFT (~66% normally, ~52% when Go Kernel Overclock Drawer open):
		// FULL INTERACTIVE 3D VOXEL COMPUTER PLANET BATTLEFIELD + ACTIVE ABILITIES DECK!
		ui.Column(c).Grow(1).MinWidth(0).FillHeight().Radius(14).Background(colDeckBg).Border(1, colBorder).Clip().Children(func() {
			// Interactive 3D Canvas (Drag to Rotate + Click Enemies to Zap + Click Slots to Build/Tune!)
			stage := ui.ButtonBase(c.Key("planetStage")).Label("计算机星球战场").FillWidth().Grow(1).Clip().Cursor(ui.CursorPointer)
			px, py, hasPtr := stage.PointerPosition()
			bounds := stage.Bounds()
			if hasPtr {
				absX, absY := bounds.X+px, bounds.Y+py
				a.hoverEnemy = sw.HitTestEnemy(absX, absY)
				if a.hoverEnemy == 0 {
					a.hoverSlot = sw.HitTestSlot(absX, absY)
				} else {
					a.hoverSlot = -1
				}
			} else {
				a.hoverEnemy = 0
				a.hoverSlot = -1
			}

			// Drag to rotate 3D Computer Planet smoothly!
			if dx, dy, dragged := stage.Dragged(); dragged {
				a.yaw += float64(dx) * 0.011
				a.pitch = max(-0.55, min(0.75, a.pitch+float64(dy)*0.008))
				a.wasDrag = true
				c.Invalidate()
			} else if !stage.Dragging() {
				a.wasDrag = false
			}

			stage.Draw(func(p *ui.Painter, r ui.Rect) {
				tSec := time.Since(a.startTime).Seconds()
				if a.staticTime > 0 {
					tSec = a.staticTime
				} else {
					p.AnimationFrameRate(30)
				}
				drawComputerPlanetBattle(p, r, InteractivePlanetState{
					TimeSec:    tSec,
					Yaw:        a.yaw,
					Pitch:      a.pitch,
					Sim:        sw,
					HoverSlot:  a.hoverSlot,
					HoverEnemy: a.hoverEnemy,
				})
			})

			if stage.Clicked() && hasPtr {
				absX, absY := bounds.X+px, bounds.Y+py
				if eid := sw.HitTestEnemy(absX, absY); eid > 0 {
					sw.ClickEnemy(eid)
					c.Invalidate()
				} else if sid := sw.HitTestSlot(absX, absY); sid >= 0 {
					sw.SelectedSlot = sid
					a.kernelOpen = false
					c.Invalidate()
				}
			}

			// Bottom Interactive Tactical Action Bar (Wave Launch + 3 Active Cooldown Skills!)
			ui.Box(c).FillWidth().Height(1).Background(colBorder)
			ui.Row(c).FillWidth().Background(colPanel).PaddingX(12).PaddingY(9).AlignItems(ui.Center).Gap(8).Children(func() {
				if !sw.WaveActive && !sw.GameOver && !sw.Victory {
					waveTxt := fmt.Sprintf("启动第 %d 波", sw.WaveNum)
					if iconBtn(c, "startWave", icoPlay, waveTxt, colEmeraldSoft, colEmerald, colEmerald, 36).Clicked() {
						a.kernelOpen = false
						sw.StartWave()
						c.Invalidate()
					}
				} else if sw.WaveActive {
					pIco, pTxt := icoPause, "暂停"
					if sw.Paused {
						pIco, pTxt = icoPlay, "继续"
					}
					if iconBtn(c, "pauseWave", pIco, pTxt, colAmberSoft, colAmber, colAmberEdge, 36).Clicked() {
						sw.Paused = !sw.Paused
						c.Invalidate()
					}
				}

				spdTxt := "1x"
				if sw.SpeedMult > 1.5 {
					spdTxt = "2x"
				}
				if iconBtn(c, "spdBtn", icoBolt, spdTxt, colPanelAlt, colText, colBorderHi, 36).Clicked() {
					if sw.SpeedMult > 1.5 {
						sw.SpeedMult = 1.0
					} else {
						sw.SpeedMult = 2.0
					}
					c.Invalidate()
				}

				// 3 Interactive Active Abilities with Live Cooldowns!
				gcTxt := "并发 GC"
				gcReady := sw.GCDCooldown <= 0
				if !gcReady {
					gcTxt = fmt.Sprintf("GC %.0fs", sw.GCDCooldown)
				}
				if iconBtn(c, "abGC", icoPool, gcTxt, abilityBg(gcReady, colEmeraldSoft), abilityFg(gcReady, colEmerald), abilityEdge(gcReady, colEmeraldEdge), 36).Disabled(!gcReady).Clicked() {
					sw.TriggerManualGC()
					c.Invalidate()
				}

				l1Txt := "L1 超频"
				l1Ready := sw.L1BoostCD <= 0
				if sw.L1BoostActive > 0 {
					l1Txt = fmt.Sprintf("超频 %.0fs", sw.L1BoostActive)
				} else if !l1Ready {
					l1Txt = fmt.Sprintf("L1 %.0fs", sw.L1BoostCD)
				}
				if iconBtn(c, "abL1", icoCache, l1Txt, abilityBg(l1Ready, colAmberSoft), abilityFg(l1Ready, colAmber), abilityEdge(l1Ready, colAmberEdge), 36).Disabled(!l1Ready).Clicked() {
					sw.TriggerL1Overclock()
					c.Invalidate()
				}

				shTxt := "熔断护盾"
				shReady := sw.ShieldCD <= 0
				if sw.ShieldActive > 0 {
					shTxt = fmt.Sprintf("护盾 %.0fs", sw.ShieldActive)
				} else if !shReady {
					shTxt = fmt.Sprintf("护盾 %.0fs", sw.ShieldCD)
				}
				if iconBtn(c, "abSh", icoShield, shTxt, abilityBg(shReady, colCyanSoft), abilityFg(shReady, colCyan), abilityEdge(shReady, colCyanEdge), 36).Disabled(!shReady).Clicked() {
					sw.TriggerCircuitShield()
					c.Invalidate()
				}

				ui.Box(c).Grow(1)
				ui.Text(c, "拖拽旋转星球 · 点 [+] 建炮台 · 点敌舰点射").FontSize(11).TextColor(colMuted)
			})
		})

		// RIGHT DOCK: Context-Sensitive Build / Live Hardware Tuner / Go Kernel Overclock Drawer!
		dockW := max(float32(390), min(winW*0.33, float32(440)))
		if a.kernelOpen {
			dockW = max(float32(495), min(winW*0.47, float32(590)))
		}
		ui.Column(c).Width(dockW).FillHeight().Radius(14).Background(colPanel).Border(1, colBorder).Padding(pad).Gap(gap).Children(func() {
			if sw.GameOver || sw.Victory {
				a.endgamePanel(c)
				return
			}
			if a.kernelOpen {
				a.kernelOverclockDrawer(c)
				return
			}
			a.tacticalDock(c)
		})
	})
}

func abilityBg(ready bool, on ui.Color) ui.Color {
	if ready {
		return on
	}
	return colDeckBg
}
func abilityFg(ready bool, on ui.Color) ui.Color {
	if ready {
		return on
	}
	return colMuted
}
func abilityEdge(ready bool, on ui.Color) ui.Color {
	if ready {
		return on
	}
	return colBorder
}

func (a *GopherCoreApp) tacticalDock(c *ui.Context) {
	sw := a.sim
	// Current Wave Intel Strip (Ultra-Concise!)
	plan := WavePlans[min(sw.WaveNum-1, len(WavePlans)-1)]
	ui.Column(c).FillWidth().Radius(10).Background(colDeckBg).Border(1, colBorder).Padding(10).Gap(4).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
			kubaiIcon(c, icoTarget, 16)
			ui.Text(c, plan.Title).FontSize(13.5).TextColor(colText).Bold()
			ui.Box(c).Grow(1)
			rem := len(sw.SpawnQueue) + len(sw.Enemies)
			if sw.WaveActive {
				ui.Text(c, fmt.Sprintf("余 %d 敌舰", rem)).Font("Consolas").FontSize(11.5).TextColor(colCrimson).Bold()
			} else {
				ui.Text(c, "备战部署中").Font("Consolas").FontSize(11.5).TextColor(colEmerald).Bold()
			}
		})
		ui.Text(c, plan.Threat).FontSize(12).TextColor(colSub).FillWidth()
	})

	// Quick 8-Slot Orbital Hardpoint Selector Row (always 1 click away!)
	ui.Row(c).FillWidth().Gap(4).Children(func() {
		for i := 0; i < 8; i++ {
			ts := &sw.Slots[i]
			sel := sw.SelectedSlot == i
			bg, fg, edge := colDeckBg, colMuted, colBorder
			lbl := fmt.Sprintf("S%d", i+1)
			if ts.Kind != TurretEmpty {
				sp := specOf(ts.Kind)
				bg, fg, edge = colPanelAlt, sp.Color, colBorderHi
				lbl = fmt.Sprintf("S%d·L%d", i+1, ts.Level(sw.KernelGold))
			}
			if sel {
				edge = colAmber
				fg = colText
			}
			if iconBtn(c, fmt.Sprintf("slot-%d", i), nil, lbl, bg, fg, edge, 26).Grow(1).Clicked() {
				sw.SelectedSlot = i
				c.Invalidate()
			}
		}
	})

	if sw.SelectedSlot < 0 || sw.SelectedSlot >= 8 {
		sw.SelectedSlot = 0
	}
	slot := &sw.Slots[sw.SelectedSlot]

	// STATE A: EMPTY SLOT -> BUILD MIDDLEWARE TURRET!
	if slot.Kind == TurretEmpty {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
			kubaiIcon(c, icoUpgrade, 17)
			ui.Text(c, fmt.Sprintf("轨道槽 S%d · 部署中间件炮台", slot.Index+1)).FontSize(14.5).TextColor(colText).Bold()
		})
		ui.Scroll(c.Key("buildList")).FillWidth().Grow(1).Gap(7).Children(func() {
			for _, sp := range TurretCatalog {
				canBuy := sw.Credits >= sp.Cost
				bg := colDeckBg
				edge := colBorder
				if sw.KernelGold[sp.Kind] {
					edge = colAmberEdge
				}
				ui.Row(c).FillWidth().Radius(10).Background(bg).Border(1, edge).Padding(9).AlignItems(ui.Center).Gap(9).Children(func() {
					kubaiIcon(c, sp.Icon, 28)
					ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
						ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
							ui.Text(c, sp.Name).FontSize(13).TextColor(colText).Bold()
							if sw.KernelGold[sp.Kind] {
								ui.Text(c, "GOLD").Font("Consolas").FontSize(10).TextColor(colAmber).Bold()
							}
						})
						ui.Text(c, sp.Counter).FontSize(11).TextColor(sp.Color)
						ui.Text(c, sp.Tech).Font("Consolas").FontSize(10.5).TextColor(colMuted)
					})
					btnBg, btnFg, btnEdge := colPanelAlt, colMuted, colBorder
					if canBuy {
						btnBg, btnFg, btnEdge = colCyanSoft, colCyan, colCyanEdge
					}
					if iconBtn(c, fmt.Sprintf("bld-%d", sp.Kind), icoBolt, fmt.Sprintf("%d", sp.Cost), btnBg, btnFg, btnEdge, 32).Disabled(!canBuy).Clicked() {
						sw.BuildTurret(slot.Index, sp.Kind)
						c.Invalidate()
					}
				})
			}
		})
		return
	}

	// STATE B: DEPLOYED TURRET -> LIVE HARDWARE TUNER + STRUCT ALIGNMENT PUZZLE + GO OVERCLOCK!
	sp := specOf(slot.Kind)
	lv := slot.Level(sw.KernelGold)
	ui.Scroll(c.Key(fmt.Sprintf("tuner-%d-%d", slot.Index, slot.Kind))).FillWidth().Grow(1).Gap(9).Children(func() {
		// Turret Header Card
		ui.Row(c).FillWidth().Radius(10).Background(colDeckBg).Border(1, sp.Color.Alpha(0.6)).Padding(10).AlignItems(ui.Center).Gap(10).Children(func() {
			kubaiIcon(c, sp.Icon, 32)
			ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
				ui.Text(c, sp.Name).FontSize(15).TextColor(colText).Bold()
				ui.Text(c, fmt.Sprintf("Lv.%d · 击杀 %d · %s", lv, slot.Kills, sp.Counter)).FontSize(11.5).TextColor(sp.Color)
			})
			if iconBtn(c, "sellT", icoTrash, "拆", colCrimsonSoft, colCrimson, colCrimsonEdge, 30).Clicked() {
				sw.SellTurret(slot.Index)
				c.Invalidate()
			}
		})

		// Interactive Hardware Architecture Switch (Tune1)
		tBg, tEdge := colDeckBg, colBorder
		if slot.Tune1 {
			tBg, tEdge = colEmeraldSoft, colEmeraldEdge
		}
		ui.Column(c).FillWidth().Radius(10).Background(tBg).Border(1, tEdge).Padding(10).Gap(6).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
				kubaiIcon(c, icoRadar, 16)
				ui.Text(c, "底层硬件调优 · "+sp.Tune1Name).FontSize(12.5).TextColor(colText).Bold()
			})
			if slot.Tune1 {
				ui.Text(c, "当前状态："+sp.Tune1On+"（已激活极限性能）").Font("Consolas").FontSize(11.5).TextColor(colEmerald).Bold()
			} else {
				ui.Text(c, "当前瓶颈："+sp.Tune1Off).Font("Consolas").FontSize(11.5).TextColor(colCrimson)
				ui.Text(c, "优化目标："+sp.Tune1On).Font("Consolas").FontSize(11.5).TextColor(colCyan)
				can := sw.Credits >= sp.Tune1Cost
				bBg, bFg, bEdge := colPanelAlt, colMuted, colBorder
				if can {
					bBg, bFg, bEdge = colAmberSoft, colAmber, colAmberEdge
				}
				if iconBtn(c, "buyTune1", icoUpgrade, fmt.Sprintf("切换优化架构（-%d 算力）", sp.Tune1Cost), bBg, bFg, bEdge, 32).FillWidth().Disabled(!can).Clicked() {
					sw.BuyTune1(slot.Index)
					c.Invalidate()
				}
			}
		})

		// Special Live Interactive Visualizer for L1 Cache Turret:
		// CLICK-TO-REORDER STRUCT MEMORY ALIGNMENT PUZZLE (40B -> 24B)!
		if slot.Kind == TurretCache {
			a.structReorderWidget(c, slot)
		}

		// Live 8-Core Cache-Line Status for L1 Turret or Sharded Turret
		if slot.Kind == TurretCache {
			slotSz := 8
			if slot.Tune1 {
				slotSz = 64
			}
			drawCacheLineBar(c, slotSz)
		}

		// REAL GO KERNEL OVERCLOCK CARD (Optional Boss-Slaying Super-Weapon!)
		isGold := sw.KernelGold[slot.Kind]
		kBg, kEdge := colCyanSoft, colCyanEdge
		if isGold {
			kBg, kEdge = colAmberSoft, colAmberEdge
		}
		ui.Column(c).FillWidth().Radius(10).Background(kBg).Border(1, kEdge).Padding(10).Gap(6).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
				kubaiIcon(c, icoCode, 17)
				if isGold {
					ui.Text(c, "Go 内核超频 · GOLD OVERDRIVE").FontSize(13).TextColor(colAmber).Bold()
				} else {
					ui.Text(c, "Go 内核超频（真实 testing.B）").FontSize(13).TextColor(colCyan).Bold()
				}
			})
			if isGold {
				ui.Text(c, fmt.Sprintf("实机基准 %.1f ns/op · 永久 +150%% 火力 + 免疫 GC STW！", sw.KernelBestNs[slot.Kind])).Font("Consolas").FontSize(11.5).TextColor(colAmber)
			} else {
				ui.Text(c, "用真实 Go 写零分配/无锁内核，跑赢本机基准即可永久升级金色炮台！").FontSize(11.5).TextColor(colSub).FillWidth()
			}
			btnTxt := "进入 Go 内核编辑器"
			if isGold {
				btnTxt = "查看 / 复测内核代码"
			}
			if iconBtn(c, "openKernel", icoCode, btnTxt, colPanel, colText, kEdge, 34).FillWidth().Clicked() {
				a.openKernelDrawer(slot.Kind)
				c.Invalidate()
			}
		})
	})
}

// structReorderWidget lets the player interactively click to reorder Go struct fields and watch 40B padding holes vanish to 24B!
func (a *GopherCoreApp) structReorderWidget(c *ui.Context, slot *TurretSlot) {
	spans, total, pad := ComputeStructLayout(slot.StructOrder)
	aligned := total <= 24
	bg, edge := colDeckBg, colBorder
	if aligned {
		bg, edge = colEmeraldSoft, colEmeraldEdge
	}
	ui.Column(c).FillWidth().Radius(10).Background(bg).Border(1, edge).Padding(10).Gap(6).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
			kubaiIcon(c, icoCache, 16)
			ui.Text(c, "交互实验：点击重排结构体消灭空洞").FontSize(12).TextColor(colText).Bold()
		})
		drawStructByteBar(c, spans, total, true)
		if aligned {
			ui.Text(c, fmt.Sprintf("✓ 对齐极致 %dB（空洞仅 %dB）· 攻速永久 +55%%！", total, pad)).Font("Consolas").FontSize(11.5).TextColor(colEmerald).Bold()
		} else {
			ui.Text(c, fmt.Sprintf("当前 %dB（浪费 %dB）· 点击「上移」把两个 8B int64 排到前面", total, pad)).FontSize(11).TextColor(colAmber)
		}
		// Clickable field order chips
		for pos, fIdx := range slot.StructOrder {
			f := alienStructFields[fIdx]
			ui.Row(c).FillWidth().Radius(7).Background(colPanel).Border(1, colBorder).PaddingX(8).PaddingY(4).AlignItems(ui.Center).Gap(6).Children(func() {
				fCol := colCyan
				if f.Size == 8 {
					fCol = colAmber
				}
				ui.Text(c, fmt.Sprintf("%s  %s (%dB)", f.Name, f.Type, f.Size)).Font("Consolas").FontSize(11.5).TextColor(fCol).Bold().Grow(1)
				if pos > 0 {
					if iconBtn(c, fmt.Sprintf("up-%d-%d", slot.Index, pos), nil, "上移", colPanelAlt, colText, colBorderHi, 22).Clicked() {
						a.sim.SwapStructField(slot.Index, pos, pos-1)
						c.Invalidate()
						return
					}
				}
			})
		}
	})
}

func (a *GopherCoreApp) kernelOverclockDrawer(c *ui.Context) {
	w := kernelWaveFor(a.kernelKind, a.waves)
	sp := specOf(a.kernelKind)

	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
		kubaiIcon(c, sp.Icon, 24)
		ui.Column(c).Grow(1).MinWidth(0).Gap(0).Children(func() {
			ui.Text(c, sp.Name+" · 内核超频").FontSize(15.5).TextColor(colText).Bold()
			ui.Text(c, w.SLAText).Font("Consolas").FontSize(11).TextColor(colAmber)
		})
		if iconBtn(c, "closeKernel", icoPlanet, "返回战场", colPanelAlt, colText, colBorderHi, 30).Disabled(a.compiling).Clicked() {
			a.kernelOpen = false
			c.Invalidate()
		}
	})

	// Concise Hardware Objective
	ui.Column(c).FillWidth().Radius(9).Background(colDeckBg).Border(1, colBorder).Padding(9).Gap(3).Children(func() {
		ui.Text(c, w.Brief).FontSize(12.5).TextColor(colText).FillWidth().FontWeight(600)
		ui.Text(c, w.HardwareFact).FontSize(11.5).TextColor(colSub).FillWidth()
	})

	// Real Benchmark Result Strip
	if a.lastReport != nil {
		rep := a.lastReport
		if !rep.Compiled {
			ui.Column(c).FillWidth().Radius(8).Background(colCrimsonSoft).Border(1, colCrimsonEdge).Padding(8).Children(func() {
				ui.Text(c, "编译错误："+rep.CompileErr).Font("Consolas").FontSize(11).TextColor(colCrimson).FillWidth()
			})
		} else if !rep.Passed {
			ui.Column(c).FillWidth().Radius(8).Background(colCrimsonSoft).Border(1, colCrimsonEdge).Padding(8).Children(func() {
				ui.Text(c, "压测未通过："+rep.FailReason).FontSize(11.5).TextColor(colCrimson).FillWidth()
			})
		} else {
			bg, fg, edge := colEmeraldSoft, colEmerald, colEmeraldEdge
			if rep.Tier == bench.TierGold {
				bg, fg, edge = colAmberSoft, colAmber, colAmberEdge
			}
			ui.Column(c).FillWidth().Radius(8).Background(bg).Border(1, edge).Padding(8).Gap(3).Children(func() {
				ui.Text(c, fmt.Sprintf("%s · %.1f ns/op · %d allocs/op · %d B/op", rep.Tier.Label(), rep.NsPerOp, rep.AllocsPerOp, rep.BytesPerOp)).Font("Consolas").FontSize(12).TextColor(fg).Bold()
				if len(rep.Escapes) > 0 && rep.AllocsPerOp > 0 {
					ui.Text(c, fmt.Sprintf("逃逸 L%d: %s", rep.Escapes[0].Line, rep.Escapes[0].Reason)).Font("Consolas").FontSize(11).TextColor(colCrimson)
				}
			})
		}
	}

	if a.kernelHint > 0 {
		ui.Column(c).FillWidth().Radius(8).Background(colAmberSoft).Border(1, colAmberEdge).Padding(8).Gap(4).Children(func() {
			switch a.kernelHint {
			case 1:
				ui.Text(c, "思路 1/2："+w.Hints[0]).FontSize(11.5).TextColor(colText).FillWidth()
			case 2:
				ui.Text(c, "实现 2/2："+w.Hints[1]).FontSize(11.5).TextColor(colText).FillWidth()
			default:
				ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
					ui.Text(c, "GOLD 极致内核蓝图").FontSize(12).TextColor(colAmber).Bold()
					ui.Box(c).Grow(1)
					if iconBtn(c, "fillRefK", icoStar, "填入 GOLD 蓝图", colAmber, colSpaceBg, colAmber, 24).Clicked() {
						a.kernelCode = strings.ReplaceAll(w.Reference, "\t", "  ")
						a.kernelVer++
						a.kernelHint = 0
						c.Invalidate()
					}
				})
			}
		})
	}

	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
		ui.Text(c, "kernel.go").Font("Consolas").FontSize(12).TextColor(colCyan).Bold()
		ui.Box(c).Grow(1)
		hLbl := []string{"思路提示", "进阶提示", "GOLD 蓝图", "收起"}[a.kernelHint]
		if iconBtn(c, "kHint", icoRadar, hLbl, colPanelAlt, colAmber, colAmberEdge, 26).Disabled(a.compiling).Clicked() {
			a.kernelHint = (a.kernelHint + 1) % 4
			c.Invalidate()
		}
		if iconBtn(c, "kReset", icoTrash, "重置", colPanelAlt, colSub, colBorder, 26).Disabled(a.compiling).Clicked() {
			a.kernelCode = strings.ReplaceAll(w.Starter, "\t", "  ")
			a.kernelVer++
			c.Invalidate()
		}
	})

	ui.TextArea(c.Key(fmt.Sprintf("kcode-%d-%d", a.kernelKind, a.kernelVer)), &a.kernelCode).
		FillWidth().Grow(1).MinHeight(150).Font("Consolas").FontSize(13).LineHeight(1.38).
		Padding(10).Radius(10).Background(colCodeBg).Border(1, colBorderHi).Disabled(a.compiling)

	fireLbl := "编译实机压测并烧录内核"
	fireBg, fireFg := colCyan, colSpaceBg
	if a.compiling {
		fireLbl = "REAL GO BENCHMARK RUNNING..."
		fireBg, fireFg = colAmberSoft, colAmber
	}
	if iconBtn(c, "flashBtn", icoBolt, fireLbl, fireBg, fireFg, fireBg, 42).FillWidth().Disabled(a.compiling).Clicked() {
		a.flashKernel()
		c.Invalidate()
	}
}

func (a *GopherCoreApp) endgamePanel(c *ui.Context) {
	sw := a.sim
	title := "计算机星球核心已失守"
	col := colCrimson
	ico := icoTarget
	if sw.Victory {
		title = "计算机星球守卫大捷！"
		col = colAmber
		ico = icoStar
	}
	ui.Column(c).Fill().Center().Gap(14).Children(func() {
		kubaiIcon(c, ico, 56)
		ui.Text(c, title).FontSize(22).TextColor(col).Bold()
		ui.Column(c).FillWidth().Radius(12).Background(colDeckBg).Border(1, colBorder).Padding(14).Gap(6).Children(func() {
			ui.Text(c, fmt.Sprintf("坚持波次：W%d / 10", sw.WaveNum)).Font("Consolas").FontSize(14).TextColor(colText).Bold()
			ui.Text(c, fmt.Sprintf("总计击毁外星舰：%d 艘", sw.TotalKills)).Font("Consolas").FontSize(14).TextColor(colCyan)
			ui.Text(c, fmt.Sprintf("已烧录 GOLD 内核：%d / 6", len(sw.KernelGold))).Font("Consolas").FontSize(14).TextColor(colAmber)
		})
		if iconBtn(c, "playAgain", icoPlay, "重新开战（保留已烧录 GOLD 内核）", colEmeraldSoft, colEmerald, colEmerald, 44).FillWidth().Clicked() {
			a.restartRun()
			c.Invalidate()
		}
	})
}
