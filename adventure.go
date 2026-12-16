package main

import (
	"fmt"
	"github.com/egoist/mygo/ui"

	"strings"
	"time"
)

const beat = 670 * time.Millisecond

func (g *Game) enter(i int) {
	g.remember()
	g.Stop = i
	g.Classic = false
	g.legacy = false
	g.menu = false
	g.page = 0
	g.startIsland(i)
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
func (a *trail) duration() time.Duration {
	if a.interval > 0 {
		return a.interval
	}
	return beat
}
func (a *trail) pose() (step, float32) {
	if len(a.run.steps) == 0 {
		return step{}, 0
	}
	if !a.playing {
		return a.run.steps[len(a.run.steps)-1], 1
	}
	elapsed := time.Since(a.start) - time.Duration(a.index)*a.duration()
	return a.run.steps[a.index], max(0, min(1, float32(elapsed)/float32(a.duration()*3/4)))
}
func (g *Game) tick(c *ui.Context) {
	a := &g.trail
	if !a.playing {
		return
	}
	a.index = int(time.Since(a.start) / a.duration())
	if a.index < len(a.run.steps) {
		c.After(time.Second / 35)
		return
	}
	a.playing = false
	a.hint = false
	g.class.hintStep = 0
	g.class.show = false
	if g.Classic {
		l := cards[g.at]
		if a.run.problem != "" {
			a.feedback = a.run.problem
			g.Review[l.Title] = true
			g.class.pin = g.focusTile() + 1
		} else {
			a.won = true
			a.feedback = l.Why
			g.Done[l.Title] = true
			delete(g.Review, l.Title)
		}
		g.save()
		c.Invalidate()
		return
	}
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
			"jump() 先离开地面，越过水坑，再落在下一格。两条指令交换顺序会怎样？",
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
func (g *Game) directory(c *ui.Context) {
	totalLevels := len(outings) + len(cards)
	ui.Column(c).Fill().Padding(24).Gap(16).Background(toneCanvas).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Box(c).Size(36, 36).Draw(logo)
			ui.Column(c).Gap(2).Children(func() {
				label(c, "课程目录", 22, toneInk).Bold()
				label(c, fmt.Sprintf("已通关 %d / %d 关 · 从零基础到 Go 区块链", g.clearedTotal(), totalLevels), 12.5, toneSub)
			})
			space(c)
			if toneButton(c, "extra", "实验室与拼装工坊", toneTealSoft, toneTealInk, toneTealEdge, 36).Clicked() {
				g.legacy = true
				g.Classic = true
				g.menu = false
				g.navigate(g.At)
				c.Invalidate()
			}
			if toneButton(c, "close", "回到游戏", tonePaper, toneInk, toneBorder, 36).Clicked() {
				g.menu = false
				c.Invalidate()
			}
		})
		ui.Row(c).FillWidth().Grow(1).Gap(16).Children(func() {
			for col := 0; col < 2; col++ {
				ui.Scroll(c.Key(col)).Grow(1).FillHeight().Padding(16).Radius(16).Background(tonePaper).Border(1, toneBorder).Gap(8).Children(func() {
					if col == 0 {
						label(c, "莓果岛  ·  12 关零基础入门", 16, toneTealInk).Bold()
						for i, l := range outings {
							name := fmt.Sprintf("%02d   %s", i+1, l.name)
							bg, fg, edge, numCol := toneCodeBg, toneInk, toneBorder, toneSub
							status := ""
							if g.Cleared[i] {
								status = "已通关 ✓"
								bg, fg, edge, numCol = toneGreenSoft, toneGreenInk, toneGreenEdge, toneGreenInk
							}
							if !g.Classic && g.Stop == i {
								status = "当前"
								bg, fg, edge, numCol = tonePrimary, tonePaper, tonePrimaryDk, tonePaper
							}
							e := ui.ButtonBase(c.Key(fmt.Sprintf("intro-%d", i))).Label(name).FillWidth().Height(38).PaddingX(12).Radius(10).Border(1, edge).Cursor(ui.CursorPointer)
							if e.Hovered() && !(!g.Classic && g.Stop == i) {
								bg = toneSand
							}
							e.Background(bg).Children(func() {
								ui.Row(c).Fill().AlignItems(ui.Center).Gap(10).Children(func() {
									label(c, fmt.Sprintf("%02d", i+1), 12.5, numCol).Font("Consolas").Bold()
									label(c, l.name, 14, fg).FontWeight(600)
									space(c)
									if status != "" {
										label(c, status, 12, numCol).FontWeight(600)
									}
								})
							})
							if e.Clicked() {
								g.enter(i)
								c.Invalidate()
								return
							}
						}
					} else {
						label(c, "Go 与区块链  ·  78 关群岛探险", 16, toneInk).Bold()
						for k, start := range starts[:len(starts)-1] {
							ui.Column(c).FillWidth().Gap(6).Padding(10).Radius(12).Background(toneCodeBg).Border(1, toneBorder).Children(func() {
								doneCount := 0
								for j := start; j < starts[k+1]; j++ {
									if g.Done[cards[j].Title] {
										doneCount++
									}
								}
								ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
									label(c, cards[start].Island, 13.5, toneInk).Bold()
									space(c)
									label(c, fmt.Sprintf("%d / %d", doneCount, starts[k+1]-start), 12, toneSub).Font("Consolas")
								})
								ui.Row(c).FillWidth().Gap(5).Children(func() {
									for j := start; j < starts[k+1]; j++ {
										fg, bg, edge := toneSub, tonePaper, toneBorder
										if g.Done[cards[j].Title] {
											fg, bg, edge = toneGreenInk, toneGreenSoft, toneGreenEdge
										}
										if g.Classic && g.at == j {
											fg, bg, edge = tonePaper, tonePrimary, tonePrimaryDk
										}
										if toneButton(c, fmt.Sprint("island", j), fmt.Sprintf("%02d", j+13), bg, fg, edge, 32).Tooltip(cards[j].Title).Grow(1).Clicked() {
											g.lessonAt(j)
											c.Invalidate()
											return
										}
									}
								})
							})
						}
					}
				})
			}
		})
	})
}

func (a *trail) trace(c *ui.Context, t palette) {
	st, _ := a.pose()
	ui.Scroll(c.Key("trace")).FillWidth().Grow(1).MinHeight(84).Gap(3).Padding(10).Background(toneCodeBg).Border(1, toneBorder).Radius(14).Children(func() {
		for i, line := range strings.Split(a.code, "\n") {
			active := a.playing && st.line == i+1
			bg, ink, numCol := toneCodeBg, toneInk, toneMuted
			if active {
				bg = toneTealSoft
				ink = toneTealInk
				numCol = tonePrimary
			}
			row := ui.Row(c).FillWidth().PaddingX(8).PaddingY(5).Radius(8).Background(bg).Gap(10).AlignItems(ui.Center).Children(func() {
				label(c, fmt.Sprintf("%02d", i+1), 12, numCol).Font("Consolas").Bold()
				label(c, strings.ReplaceAll(line, "\t", "  "), 15, ink).Font("Consolas").Grow(1).MinWidth(0)
			})
			if active {
				row.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollCenter})
			}
		}
	})
}
