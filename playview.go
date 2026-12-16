package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

// Radix Sand x Flexoki inspired tokens (90% warm paper/sand neutral, 9% semantic, 1% primary accent).
var (
	toneCanvas    = hue("#f2f0e5")
	tonePaper     = hue("#fffcf0")
	toneCodeBg    = hue("#f5f3ea")
	toneSand      = hue("#eceae0")
	toneFooter    = hue("#f8f6ee")
	toneBorder    = hue("#dcd9cc")
	toneInk       = hue("#1c1b1a")
	toneSub       = hue("#5c5a54")
	toneMuted     = hue("#8f8c82")
	tonePrimary   = hue("#24837b")
	tonePrimaryDk = hue("#1b6861")
	toneTealSoft  = hue("#eaf4f1")
	toneTealEdge  = hue("#bfe0d8")
	toneTealInk   = hue("#155952")
	toneAmberSoft = hue("#fdf5e2")
	toneAmberEdge = hue("#e5c47b")
	toneAmberInk  = hue("#84540c")
	toneGreen     = hue("#347a49")
	toneGreenSoft = hue("#edf6ea")
	toneGreenEdge = hue("#b8dab0")
	toneGreenInk  = hue("#245c34")
	toneRedSoft   = hue("#fdf0ee")
	toneRedEdge   = hue("#ebbcb4")
	toneRedInk    = hue("#9c2d25")
)

func toneButton(c *ui.Context, id, s string, bg, fg, edge ui.Color, h float32) ui.Element {
	e := ui.ButtonBase(c.Key(id)).Label(s).Height(h).PaddingX(12).Radius(9).Border(1, edge).Cursor(ui.CursorPointer).Center()
	if e.Hovered() {
		bg = bg.Mix(fg, .08)
	}
	return e.Background(bg).Children(func() { label(c, s, 13, fg).FontWeight(600) })
}

func (g *Game) clearedTotal() int {
	n := len(g.Done)
	for _, ok := range g.Cleared {
		if ok {
			n++
		}
	}
	return n
}

func (g *Game) programPanel(c *ui.Context, t palette) {
	a, q := &g.trail, &g.class
	if a.playing {
		a.trace(c, t)
		return
	}
	if q.free {
		ui.TextArea(c.Key(fmt.Sprintf("script-%d", a.version)), &a.code).FillWidth().Grow(1).MinHeight(86).Font("Consolas").FontSize(15).LineHeight(1.38).Padding(12).Radius(12).Background(toneCodeBg).Border(1, toneBorder).Disabled(q.worker != nil).Placeholder("在这里写 Go 代码，例如 walk(2)")
		if a.last != a.code {
			a.dirty()
			q.frames = nil
			q.confirm = false
			c.Invalidate()
		}
		ui.Row(c).FillWidth().Gap(6).Children(func() {
			add := func(s, text string) {
				if toneButton(c, s, s, tonePaper, toneInk, toneBorder, 32).Grow(1).Disabled(q.worker != nil).Clicked() {
					a.append(text)
					q.frames = nil
					q.confirm = false
					c.Invalidate()
				}
			}
			add("walk · 走", "walk(1)")
			add("jump · 跳", "jump()")
			if g.Classic {
				op := missions[g.at].op
				if op != "walk" && op != "fmt.Println" {
					add(op, op+"()")
				}
			}
			if toneButton(c, "undo", "撤一行", toneSand, toneSub, toneBorder, 32).Disabled(q.worker != nil).Clicked() {
				s := strings.TrimSpace(a.code)
				g.setCode(s[:max(0, strings.LastIndex(s, "\n"))])
				c.Invalidate()
			}
		})
		return
	}
	g.puzzlePanel(c, t)
}

func (g *Game) advance() {
	if !g.Classic {
		if g.Stop+1 < len(outings) {
			g.enter(g.Stop + 1)
		} else {
			g.lessonAt(0)
		}
		return
	}
	if g.at+1 < len(cards) {
		g.lessonAt(g.at + 1)
	} else {
		g.menu = true
	}
}

func (g *Game) adventure(c *ui.Context) {
	a, q := &g.trail, &g.class
	t := themes[0]
	if a.last != a.code {
		a.dirty()
	}
	g.poll(c)
	g.tick(c)
	w, h := c.Size()
	title, task, area := outings[g.Stop].name, outings[g.Stop].task, "莓果岛"
	num := g.Stop + 1
	totalLevels := len(outings) + len(cards)
	if g.Classic {
		title, task, area = cards[g.at].Title, missions[g.at].story, cards[g.at].Island[3:]
		num = 13 + g.at
	}
	pad, gap := float32(18), float32(12)
	if h < 720 {
		pad = 13
		gap = 8
	}
	busy := q.worker != nil || a.playing
	ui.Column(c).Fill().Padding(pad).Gap(gap).Background(toneCanvas).Children(func() {
		// Top Header Bar
		ui.Row(c).FillWidth().Height(40).AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Box(c).Size(36, 36).Draw(logo)
			ui.Column(c).Gap(0).Children(func() {
				label(c, "ArcChain", 18, toneInk).Bold()
			})
			space(c)
			ui.Row(c).Height(34).PaddingX(12).Radius(9).Background(tonePaper).Border(1, toneBorder).AlignItems(ui.Center).Gap(10).Children(func() {
				label(c, area, 13, toneInk).Bold()
				label(c, fmt.Sprintf("%02d / %d", num, totalLevels), 13, tonePrimary).Font("Consolas").Bold()
				ui.Box(c).Width(56).Height(6).Radius(3).Background(toneSand).Draw(func(p *ui.Painter, r ui.Rect) {
					frac := float32(g.clearedTotal()) / float32(totalLevels)
					if frac > 0 {
						r.W = max(5, r.W*frac)
						p.Fill(r, tonePrimary, 3)
					}
				})
			})
			if toneButton(c, "pace", fmt.Sprintf("%d× 速度", 1<<g.Fast), tonePaper, toneSub, toneBorder, 34).Disabled(busy).Clicked() {
				g.Fast = (g.Fast + 1) % 3
				g.save()
				c.Invalidate()
			}
			if toneButton(c, "menu", "课程目录", tonePaper, toneInk, toneBorder, 34).Disabled(q.worker != nil).Clicked() {
				g.remember()
				g.save()
				g.menu = true
				c.Invalidate()
			}
		})

		// Main Split Workspace
		ui.Row(c).FillWidth().Grow(1).Gap(14).Children(func() {
			// Left 3D Voxel Stage Card
			ui.Column(c).Grow(1).MinWidth(0).FillHeight().Radius(18).Background(tonePaper).Border(1, toneBorder).Clip().Children(func() {
				stage := ui.ButtonBase(c.Key("meadow")).Label("点路面写指令").FillWidth().Grow(1).Clip().Cursor(ui.CursorPointer)
				x, y, _ := stage.PointerPosition()
				stage.Draw(func(p *ui.Painter, r ui.Rect) { p.Clip(r, 0, func() { g.meadow(p, r) }) })
				if stage.Clicked() && !busy {
					g.inspect(hitTile(stage.Bounds(), len(g.terrain()), x, y))
					c.Invalidate()
				}
				// High-contrast Stage Footer Status Bar
				ui.Box(c).FillWidth().Height(1).Background(toneBorder)
				ui.Row(c).FillWidth().Background(toneFooter).PaddingX(14).PaddingY(10).AlignItems(ui.Center).Gap(8).Children(func() {
					if num > 1 && toneButton(c, "prev", "‹ 上一关", tonePaper, toneInk, toneBorder, 30).Disabled(busy).Clicked() {
						if g.Classic && g.at > 0 {
							g.lessonAt(g.at - 1)
						} else if g.Classic {
							g.enter(len(outings) - 1)
						} else {
							g.enter(g.Stop - 1)
						}
						c.Invalidate()
						return
					}
					st, f := a.pose()
					berriesTotal := strings.Count(g.terrain(), "*")
					berriesGot := 0
					pos := 0
					if a.playing || a.won || a.feedback != "" {
						berriesGot = st.berries
						if f < 1 && strings.HasSuffix(st.action, "，吃到草莓！") {
							berriesGot--
						}
						pos = st.to
					}
					pill := func(text string, bg, fg, edge ui.Color) {
						ui.Box(c).Radius(7).Background(bg).Border(1, edge).PaddingX(8).PaddingY(4).Children(func() {
							label(c, text, 12.5, fg).FontWeight(600)
						})
					}
					bBg, bFg, bEdge := tonePaper, toneInk, toneBorder
					if berriesTotal > 0 && berriesGot == berriesTotal {
						bBg, bFg, bEdge = toneGreenSoft, toneGreenInk, toneGreenEdge
					}
					pill(fmt.Sprintf("草莓 %d/%d", berriesGot, berriesTotal), bBg, bFg, bEdge)
					pill(fmt.Sprintf("位置 %d/%d", pos, len(g.terrain())-1), tonePaper, toneSub, toneBorder)
					if g.Classic && g.currentDevice().active {
						d := g.currentDevice()
						dBg, dFg, dEdge := toneAmberSoft, toneAmberInk, toneAmberEdge
						if d.ready {
							dBg, dFg, dEdge = toneGreenSoft, toneGreenInk, toneGreenEdge
						}
						pill(missions[g.at].op+" = "+shortText(d.value, 14), dBg, dFg, dEdge)
					}
					msg := "点击岛上格子可查看提示"
					if !g.Classic && q.free {
						msg = "点路面自动写指令 · 点 0 清空"
					} else if g.Classic && q.free {
						msg = "空行和注释不计入行数上限"
					} else if g.Classic {
						msg = "点击岛上装置可定位提示"
					}
					if g.warning != "" {
						msg = g.warning
					}
					space(c)
					label(c, msg, 12.5, toneSub).FontWeight(600)
				})
			})

			// Right Teaching & Coding Panel
			width := max(float32(412), min(w*.40, float32(520)))
			ui.Column(c).Width(width).FillHeight().Radius(18).Background(tonePaper).Border(1, toneBorder).Padding(pad).Gap(gap).Children(func() {
				ui.Column(c).FillWidth().Gap(4).Children(func() {
					label(c, title, 22, toneInk).Bold()
					label(c, task, 15, toneSub).FillWidth().LineHeight(1.42).FontWeight(600)
				})
				g.coach(c, t)
				// Mode Switcher & Action Bar
				ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Row(c).Padding(3).Radius(10).Background(toneSand).Gap(3).Children(func() {
						for i, name := range []string{"引导", "自己写"} {
							active := q.free == (i == 1)
							bg, fg, edge := toneSand, toneSub, toneSand
							if active {
								bg, fg, edge = tonePaper, toneTealInk, toneBorder
							}
							if toneButton(c, name, name, bg, fg, edge, 28).Disabled(busy).Clicked() && !active {
								g.switchMode()
								c.Invalidate()
							}
						}
					})
					space(c)
					if q.free {
						lines := countLines(a.code)
						lim := g.limit()
						col := toneSub
						if lines > lim {
							col = toneRedInk
						}
						label(c, fmt.Sprintf("%d / %d 行", lines, lim), 12.5, col).Font("Consolas").Bold()
						if strings.TrimSpace(a.code) == "" {
							if toneButton(c, "borrow", "带入标准写法", toneTealSoft, toneTealInk, toneTealEdge, 28).Disabled(busy).Clicked() {
								g.setCode(q.solution)
								c.Invalidate()
							}
						} else if toneButton(c, "clear", "清空", toneSand, toneSub, toneBorder, 28).Disabled(busy).Clicked() {
							g.resetLevel()
							c.Invalidate()
						}
					} else {
						stateText := "选 1 处关键代码"
						if a.playing {
							stateText = "逐行执行中"
						} else if a.won {
							stateText = "标准写法已通过"
						} else if q.selected >= 0 {
							stateText = "已填入 · 可运行"
						}
						label(c, stateText, 12, toneSub).FontWeight(600)
						if q.selected >= 0 && !a.playing {
							if toneButton(c, "reset", "重置", toneSand, toneSub, toneBorder, 28).Disabled(busy).Clicked() {
								g.resetLevel()
								c.Invalidate()
							}
						}
					}
				})
				g.programPanel(c, t)
				// Primary Execution CTA Row
				ui.Row(c).FillWidth().Gap(8).Children(func() {
					runTitle := "▶   运行"
					runBg := tonePrimary
					if a.playing {
						runTitle = "■   停止"
						runBg = toneRedInk
					} else if a.won {
						runTitle = "↻   重玩"
						runBg = toneSand
					} else if q.confirm {
						runTitle = "确认本机运行"
						runBg = toneAmberInk
					} else if q.worker != nil {
						runTitle = "正在编译…"
					}
					runFg := tonePaper
					runEdge := runBg
					if a.won {
						runFg = toneInk
						runEdge = toneBorder
					}
					if toneButton(c, "run", runTitle, runBg, runFg, runEdge, 44).Grow(1).Disabled(q.worker != nil).Clicked() {
						g.launch()
						c.Invalidate()
					}
					if a.won {
						nextText := "下一关   →"
						if g.Classic && g.at == len(cards)-1 {
							nextText = "回到目录"
						}
						if toneButton(c, "advance", nextText, tonePrimary, tonePaper, tonePrimaryDk, 44).Grow(2).Clicked() {
							g.advance()
							c.Invalidate()
						}
					}
				})
			})
		})
	})
}
