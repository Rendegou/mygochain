package main

import (
	"fmt"
	"github.com/egoist/mygo/ui"

	"strings"
	"time"
)

const beat = 670 * time.Millisecond

func (g *Game) enter(i int) {
	g.Stop = i
	g.Classic = false
	g.legacy = false
	g.menu = false
	g.page = 0
	g.trail = trail{code: outings[i].seed, version: g.trail.version + 1}
	g.save()
}
func (a *trail) edit(s string) {
	a.code = s
	a.version++
	a.dirty()
}
func (a *trail) dirty() {
	a.run = trip{}
	a.index = 0
	a.last = a.code
	a.playing = false
	a.won = false
	a.feedback = ""
}
func (a *trail) append(code string) {
	a.edit(strings.TrimSpace(strings.TrimSpace(a.code) + "\n" + code))
}
func (a *trail) begin(i int) {
	a.dirty()
	a.hint = false
	a.run = play(outings[i], a.code)
	a.index = 0
	a.start = time.Now()
	a.playing = true
}
func (a *trail) pose() (step, float32) {
	if len(a.run.steps) == 0 {
		return step{}, 0
	}
	if !a.playing {
		return a.run.steps[len(a.run.steps)-1], 1
	}
	elapsed := time.Since(a.start) - time.Duration(a.index)*beat
	return a.run.steps[a.index], max(0, min(1, float32(elapsed)/float32(beat*3/4)))
}
func (g *Game) tick(c *ui.Context) {
	a := &g.trail
	if !a.playing {
		return
	}
	a.index = int(time.Since(a.start) / beat)
	if a.index < len(a.run.steps) {
		c.After(time.Second / 35)
		return
	}
	a.playing = false
	if a.run.problem != "" {
		a.feedback = a.run.problem
		if a.run.line > 0 {
			a.feedback = fmt.Sprintf("第 %d 行  ·  %s", a.run.line, a.feedback)
		}
	} else {
		a.won = true
		a.feedback = []string{
			"小链吃到了草莓！括号里的数决定走多远。再把数字改大一点，看看会发生什么。",
			"走四格可以一次走完，也可以分好几行写。只要落点相同，都算成功。",
			"跳() 先离开地面，越过水坑，再落在下一格。两条指令交换顺序会怎样？",
			"你安排了一整段路线。小链严格按照你写的顺序行动。",
			"你写下的文字是输入，小链说出来的内容就是输出。",
			"不加引号时，Go 先算出 5，再把结果交给小链。",
			"一个名字可以在好几行里用。改一次，后面所有读取它的地方都会跟着变。",
			"更新前走 2，更新后走 3。变量的值可以随着代码运行而变化。",
			"三次跳跃只需要写一次动作。循环会重复执行大括号里的内容。",
			"每轮先走后跳。整个组合重复了两次，路线就走完了。",
			"同一段代码会观察环境，选择不同动作。这就叫条件判断。",
			"这次是小链自己读出收获。你已经会让程序按顺序行动、做判断、重复执行和报告结果。",
		}[g.Stop]
		g.Cleared[g.Stop] = true
		g.save()
	}
	c.Invalidate()
}
func (g *Game) adventure(c *ui.Context) {
	t := themes[0]
	a := &g.trail
	l := outings[g.Stop]
	if a.last != a.code {
		a.dirty()
	}
	g.tick(c)
	w, h := c.Size()
	ui.Column(c).Fill().Padding(20).Gap(16).Background(hue("#f3f6f5")).Children(func() {
		ui.Row(c).FillWidth().Height(38).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Box(c).Size(38, 38).Draw(logo)
			label(c, "ArcChain", 19, t.ink).Bold()
			space(c)
			if button(c, "menu", "课程目录", t.paper, t.sub, 35).Clicked() {
				g.menu = true
				c.Invalidate()
			}
		})
		ui.Row(c).FillWidth().Grow(1).Gap(18).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).FillHeight().Radius(23).Background(t.paper).Clip().Children(func() {
				stage := ui.ButtonBase(c.Key("meadow")).Label("点路面写指令").FillWidth().Grow(1).Clip().Cursor(ui.CursorPointer)
				px, py, _ := stage.PointerPosition()
				stage.Draw(func(p *ui.Painter, r ui.Rect) { p.Clip(r, 22, func() { g.meadow(p, r) }) })
				if stage.Clicked() && !a.playing {
					r := stage.Bounds()
					i := hitTile(r, len(l.terrain), px, py)
					if i >= 0 {
						run := play(l, a.code)
						pos := 0
						if len(run.steps) > 0 {
							pos = run.steps[len(run.steps)-1].to
						}
						switch {
						case i == 0:
							a.edit("")
						case i <= pos:
							a.edit(fmt.Sprintf("走(%d)", i))
						case i == pos+2 && l.terrain[pos+1] == '~':
							a.append("跳()")
						default:
							a.append(fmt.Sprintf("走(%d)", i-pos))
						}
					} else {
						a.feedback = "点脚下的 0 可以清空。点前方的路面会在代码末尾加上动作。"
					}
					c.Invalidate()
				}
				ui.Column(c).FillWidth().Padding(20).Gap(8).Children(func() {
					s, col := "小链在等你的指令", t.ink
					msg := "点路面可以写代码。每次运行，小链都会从第 0 格出发。"
					if a.playing {
						st, phase := a.pose()
						s = fmt.Sprintf("正在执行第 %d 行", st.line)
						msg = st.action
						if phase < 1 && strings.HasSuffix(msg, "，吃到草莓！") {
							msg = strings.TrimSuffix(msg, "，吃到草莓！")
							st.berries--
						}
						if phase < .72 && st.kind == "splash" {
							msg = "前面是水坑！"
						}
						if st.berries > 0 {
							msg += fmt.Sprintf("    ·    草莓 %d / %d", st.berries, strings.Count(l.terrain, "*"))
						}
						col = t.accent
					} else if a.feedback != "" {
						msg = a.feedback
						if a.won {
							s = "草莓到手！"
							col = t.green
						} else {
							s = "小链停下了"
							col = hue("#aa582e")
						}
					}
					if g.warning != "" {
						msg += "  " + g.warning
					}
					label(c, s, 16, col).Bold()
					note(c, msg, t.sub)
				})
			})
			width := max(float32(373), min(w*.365, float32(500)))
			pad := float32(24)
			gap := float32(16)
			if h < 735 {
				pad = 16
				gap = 10
			}
			ui.Column(c).Width(width).FillHeight().Radius(22).Background(t.paper).Padding(pad).Gap(gap).Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
					label(c, fmt.Sprintf("莓果岛     %02d / %02d", g.Stop+1, len(outings)), 13, t.green).Bold()
					space(c)
					if g.Stop > 0 && button(c, "back", "上一关", t.bg, t.sub, 30).Clicked() {
						g.enter(g.Stop - 1)
						c.Invalidate()
						return
					}
				})
				label(c, l.name, 25, t.ink).Bold()
				label(c, l.task, 17, t.ink).FillWidth().LineHeight(1.4).FontWeight(600)
				desc := l.lesson
				if a.hint {
					desc = l.hint
				}
				note(c, desc, t.sub)
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
					label(c, "我的代码", 14, t.ink).Bold()
					space(c)
					hint := "提示"
					if a.hint {
						hint = "返回讲解"
					}
					if button(c, "tip", hint, t.soft, t.accent, 29).Clicked() {
						a.hint = !a.hint
						c.Invalidate()
					}
					if button(c, "clear", "清空", t.bg, t.sub, 29).Disabled(a.playing).Clicked() {
						a.edit("")
						c.Invalidate()
					}
				})
				if a.playing {
					a.trace(c, t)
				} else {
					ui.TextArea(c.Key(fmt.Sprintf("script-%d", a.version)), &a.code).FillWidth().Grow(1).MinHeight(84).Font("Consolas").FontSize(17).LineHeight(1.32).TextColor(hue("#194457")).Padding(16).Radius(14).Border(1, hue("#d5e6e4")).Background(hue("#f4f9f8")).Placeholder("从下面选动作，或直接写代码")
				}
				if a.code != a.last {
					a.dirty()
					c.Invalidate()
				}
				ui.Row(c).FillWidth().Gap(7).Children(func() {
					action := func(text, src string) {
						if button(c, text, text, t.bg, t.ink, 37).Grow(1).Disabled(a.playing).Clicked() {
							a.append(src)
							c.Invalidate()
						}
					}
					action("走一步", "走(1)")
					if g.Stop >= 2 {
						action("跳一下", "跳()")
					}
					if g.Stop >= 4 {
						action("说句话", `fmt.Println("出发啦")`)
					}
					if button(c, "undo", "撤一行", t.bg, t.sub, 37).Disabled(a.playing).Clicked() {
						s := strings.TrimSpace(a.code)
						a.edit(s[:max(0, strings.LastIndex(s, "\n"))])
						c.Invalidate()
					}
				})
				ui.Row(c).FillWidth().Gap(8).Children(func() {
					title := "▶    运行"
					if a.playing {
						title = "停止"
					} else if a.won {
						title = "再玩一次"
					}
					if button(c, "play", title, hue("#167963"), t.paper, 52).Grow(1).Clicked() {
						if a.playing {
							a.dirty()
						} else {
							a.begin(g.Stop)
						}
						c.Invalidate()
					}
					if a.won {
						text := "下一关   →"
						if g.Stop == len(outings)-1 {
							text = "去 Go 课堂"
						}
						if button(c, "advance", text, t.soft, t.accent, 52).Grow(1).Clicked() {
							if g.Stop+1 < len(outings) {
								g.enter(g.Stop + 1)
							} else {
								g.Classic = true
								g.lessonAt(g.At)
							}
							c.Invalidate()
						}
					}
				})
			})
		})
	})
}
func (g *Game) directory(c *ui.Context) {
	t := themes[0]
	ui.Column(c).Fill().Padding(28).Gap(16).Background(t.bg).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			label(c, "课程目录", 24, t.ink).Bold()
			space(c)
			if button(c, "extra", "实验室与其他练习", t.soft, t.accent, 36).Clicked() {
				g.legacy = true
				g.Classic = true
				g.menu = false
				g.navigate(g.At)
				c.Invalidate()
			}
			space(c)
			if button(c, "close", "回到游戏", t.paper, t.sub, 36).Clicked() {
				g.menu = false
				c.Invalidate()
			}
		})
		ui.Row(c).FillWidth().Grow(1).Gap(20).Children(func() {
			for col := 0; col < 2; col++ {
				ui.Scroll(c.Key(col)).Grow(1).FillHeight().Padding(16).Radius(16).Background(t.paper).Gap(7).Children(func() {
					if col == 0 {
						label(c, "莓果岛    ·    写代码带小链探险", 17, t.green).Bold()
						for i, l := range outings {
							name := fmt.Sprintf("%02d     %s", i+1, l.name)
							if g.Cleared[i] {
								name += "    ✓"
							}
							if button(c, name, name, t.bg, t.ink, 38).FillWidth().Clicked() {
								g.enter(i)
								c.Invalidate()
								return
							}
						}
					} else {
						label(c, "Go 与区块链    ·    进阶练习", 17, t.accent).Bold()
						for _, i := range starts[:len(starts)-1] {
							s := cards[i].Island
							if button(c, s, s, t.bg, t.ink, 38).FillWidth().Clicked() {
								g.menu = false
								g.Classic = true
								g.lessonAt(i)
								c.Invalidate()
								return
							}
						}
					}
				})
			}
		})
	})
}

func (a *trail) trace(c *ui.Context, t palette) {
	st, _ := a.pose()
	ui.Scroll(c.Key("trace")).FillWidth().Grow(1).MinHeight(84).Gap(2).Padding(9).Background(hue("#f4f9f8")).Radius(14).Children(func() {
		for i, line := range strings.Split(a.code, "\n") {
			active := st.line == i+1
			bg, ink := hue("#f4f9f8"), t.ink
			if active {
				bg = hue("#c7efda")
				ink = hue("#14573f")
			}
			row := ui.Row(c).FillWidth().Padding(6).Radius(7).Background(bg).Gap(10).Children(func() {
				label(c, fmt.Sprintf("%02d", i+1), 13, t.sub).Font("Consolas")
				label(c, strings.ReplaceAll(line, "\t", "    "), 16, ink).Font("Consolas").Grow(1).MinWidth(0)
			})
			if active {
				row.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollCenter})
			}
		}
	})
}
