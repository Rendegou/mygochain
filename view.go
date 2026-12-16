package main

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"strings"
	"time"
)

type palette struct{ frame, bg, paper, ink, sub, accent, soft, line, green, tree, grass, stone ui.Color }

func colors(s string) palette {
	v := strings.Fields(s)
	a := make([]ui.Color, len(v))
	for i, x := range v {
		a[i] = ui.Hex("#" + x)
	}
	return palette{a[0], a[1], a[2], a[3], a[4], a[5], a[6], a[7], a[8], a[9], a[10], a[11]}
}

var themes = []palette{
	colors("eaeff4 f7f9fb ffffff 203448 586d83 238da9 e0f2f7 dce6ee 298067 338f80 9bd9ba 92a9bd"),
	colors("eae7e1 f7f5f0 fffefa 34382d 746e64 657d51 e8efdd e2ded2 567c5e 739a5b cbd690 b3a78e"),
	colors("e9eaf5 f6f6fc ffffff 303655 666887 6658b1 ebe8fc e1e1ef 317b76 568999 a5d8cf 9e9cbe"),
	colors("181f2a 202938 283445 e8edf6 a9bad2 57bfd8 284657 38475c 77d1a6 27827d 70b7a4 667c96"),
}
var names = []string{"北欧", "原木", "暮紫", "深夜"}

func label(c *ui.Context, s string, size float32, col ui.Color) ui.Element {
	return ui.Text(c, s).FontSize(size).TextColor(col)
}
func note(c *ui.Context, s string, col ui.Color) { label(c, s, 14, col).FillWidth().LineHeight(1.56) }
func space(c *ui.Context)                        { ui.Box(c).Grow(1) }
func button(c *ui.Context, id, s string, bg, fg ui.Color, h float32) ui.Element {
	e := ui.ButtonBase(c.Key(id)).Label(s).Height(h).PaddingX(12).Radius(9).Cursor(ui.CursorPointer).Center()
	if e.Hovered() {
		bg = bg.Mix(fg, .1)
	}
	return e.Background(bg).Children(func() { label(c, s, 13, fg).FontWeight(600) })
}
func (g *Game) view(c *ui.Context) {
	if g.menu {
		c.SetTheme(ui.LightTheme())
		g.directory(c)
		return
	}
	if !g.Classic {
		c.SetTheme(ui.LightTheme())
		g.adventure(c)
		return
	}
	if !g.legacy {
		c.SetTheme(ui.LightTheme())
		g.adventure(c)
		return
	}
	t := themes[g.Palette]
	if g.Palette == 3 {
		c.SetTheme(ui.DarkTheme())
	} else {
		c.SetTheme(ui.LightTheme())
	}
	w, _ := c.Size()
	left, right := float32(216), min(float32(418), w*.326)
	if w < 1140 {
		left = 181
	}
	if g.program != nil {
		select {
		case out := <-g.program:
			g.program = nil
			if g.mode == 2 && g.at == g.programAt {
				g.result = out
			}
		default:
			c.After(90 * time.Millisecond)
		}
	}
	ui.Row(c).Fill().Gap(10).Padding(10).Background(t.frame).Children(func() {
		ui.Column(c).Width(left).FillHeight().Padding(6).Gap(12).Children(func() { g.sidebar(c, t) })
		ui.Column(c).Grow(1).MinWidth(0).FillHeight().Radius(19).Background(t.bg).Clip().Children(func() {
			if g.page == 5 {
				g.workshop(c, t)
				return
			}
			if g.page == 2 {
				g.laboratory(c, t)
				return
			}
			if g.page >= 3 {
				g.finish(c, t)
				return
			}
			g.center(c, t)
		})
		if g.page != 2 && g.page < 3 {
			ui.Column(c).Width(right).FillHeight().Radius(19).Background(t.paper).Padding(18).Gap(14).Children(func() { g.studio(c, t) })
		}
	})
}
func (g *Game) sidebar(c *ui.Context, t palette) {
	ui.Row(c).Gap(10).AlignItems(ui.Center).Height(54).Children(func() {
		ui.Box(c).Size(38, 38).Radius(12).Background(t.accent).Draw(func(p *ui.Painter, r ui.Rect) {
			w := world{p, r.X + 19, r.Y + 24, 12}
			w.cube(-.52, -.52, 0, 1.04, 1.04, .92, ui.Hex("#ffffff"))
		})
		ui.Column(c).Gap(1).Children(func() { label(c, "ArcChain", 19, t.ink).Bold(); label(c, "STUDIO   /   GO", 10, t.sub).Bold() })
	})
	ui.Column(c).Background(t.paper).Radius(13).Padding(13).Gap(9).FillWidth().Children(func() {
		ui.Row(c).FillWidth().Children(func() {
			label(c, "学习进度", 12, t.sub)
			space(c)
			label(c, fmt.Sprintf("%d / %d", len(g.Done), len(cards)), 13, t.accent).Bold()
		})
		ui.Box(c).Height(6).FillWidth().Radius(3).Background(t.frame).Draw(func(p *ui.Painter, r ui.Rect) {
			r.W *= float32(len(g.Done)) / float32(len(cards))
			if r.W > 0 {
				p.Fill(r, t.accent, 3)
			}
		})
		label(c, fmt.Sprintf("%d  晶石     ·     %d  远征徽章", len(g.Done)*10, g.Stars), 11, t.sub)
	})
	if button(c, "courses", "‹    莓果岛与目录", t.paper, t.accent, 34).FillWidth().Clicked() {
		g.menu = true
		c.Invalidate()
	}
	ui.Scroll(c).Grow(1).FillWidth().Gap(3).Children(func() {
		for ch, start := range starts[:len(starts)-1] {
			end := starts[ch+1]
			count := 0
			target := start
			for i := start; i < end; i++ {
				if g.Done[cards[i].Title] {
					count++
				} else if target == start && g.Done[cards[start].Title] {
					target = i
				}
			}
			selected := g.chapter() == ch && g.page == 0
			bg, fg := t.frame, t.sub
			if selected {
				bg, fg = t.paper, t.accent
			}
			name := cards[start].Island
			e := ui.ButtonBase(c.Key(name)).Label(name).FillWidth().Height(31).Radius(9).PaddingX(10).Cursor(ui.CursorPointer)
			if e.Hovered() {
				bg = t.soft
			}
			e.Background(bg).Children(func() {
				ui.Row(c).Fill().AlignItems(ui.Center).Gap(10).Children(func() {
					label(c, name[:2], 12, fg).Font("Consolas").Bold()
					label(c, name[3:], 13, fg).FontWeight(600)
					space(c)
					if count == end-start {
						label(c, "✓", 14, t.green)
					} else {
						label(c, fmt.Sprint(count), 11, fg)
					}
				})
			})
			if e.Clicked() {
				if selected && g.journey == nil {
					g.guide = 0
					g.list = !g.list
				} else {
					g.navigate(target)
					g.list = true
				}
				c.Invalidate()
				return
			}
		}
	})
	if button(c, "work", "拼装工坊", t.paper, t.ink, 36).FillWidth().Clicked() {
		g.work.open(g.chapter())
		g.page = 5
		c.Invalidate()
	}
	if button(c, "lab", "◇    体素实验室", t.paper, t.ink, 36).FillWidth().Clicked() {
		g.page = 2
		g.lab.reset()
		c.Invalidate()
	}
	title := "✧    随机远征"
	if g.journey != nil || g.page != 0 {
		title = "‹    回到主线"
	}
	if button(c, "trip", title, t.paper, t.ink, 36).FillWidth().Clicked() {
		if g.journey != nil || g.page != 0 {
			g.navigate(g.At)
		} else if len(g.Done)+len(g.Review) > 0 {
			g.expedition()
		} else {
			g.message = "先试一关，远征会从学过的内容中抽题。"
		}
		c.Invalidate()
	}
	ui.Row(c).AlignItems(ui.Center).Gap(7).Children(func() {
		label(c, names[g.Palette], 12, t.sub)
		space(c)
		for i, p := range themes {
			b := ui.ButtonBase(c.Key(i)).Label(names[i]).Size(23, 23).Radius(12).Background(p.accent).Cursor(ui.CursorPointer)
			if i == g.Palette {
				b.Border(3, t.paper)
			}
			if b.Clicked() {
				g.Palette = i
				g.save()
				c.Invalidate()
			}
		}
	})
	if g.warning != "" {
		label(c, g.warning, 11, t.ink)
	}
}
func (g *Game) center(c *ui.Context, t palette) {
	l := cards[g.at]
	ch := g.chapter()
	start, end := starts[ch], starts[ch+1]
	ui.Row(c).FillWidth().Padding(18).AlignItems(ui.Center).Children(func() {
		if button(c, "map", l.Island+"   ﹀", t.paper, t.ink, 34).Clicked() {
			g.guide = 0
			g.list = !g.list
			c.Invalidate()
		}
		space(c)
		if g.journey != nil {
			label(c, fmt.Sprintf("远征  ·  余 %d 关   %s", len(g.journey), strings.Repeat("♥", g.lives)), 13, t.accent)
		} else {
			ui.Row(c).Gap(5).Children(func() {
				for i := start; i < end; i++ {
					bg, fg := t.frame, t.sub
					if g.Done[cards[i].Title] {
						bg, fg = t.soft, t.green
					}
					if g.at == i {
						bg, fg = t.accent, t.paper
					}
					if button(c, fmt.Sprint("step", i), fmt.Sprint(i-start+1), bg, fg, 30).Width(30).PaddingX(0).Clicked() {
						g.navigate(i)
						c.Invalidate()
						return
					}
				}
			})
		}
	})
	if g.guide > 0 {
		g.guideView(c, t)
		return
	}
	if g.list && g.journey == nil {
		ui.Scroll(c).Grow(1).FillWidth().Padding(22).Gap(10).Children(func() {
			label(c, "选择一关", 22, t.ink).Bold()
			for i := start; i < end; i++ {
				s := fmt.Sprintf("0%d     %s", i-start+1, cards[i].Title)
				if g.Done[cards[i].Title] {
					s += "     ✓"
				}
				if button(c, s, s, t.paper, t.ink, 48).FillWidth().Clicked() {
					g.navigate(i)
					c.Invalidate()
					return
				}
			}
		})
		return
	}
	ui.Column(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
		label(c, fmt.Sprintf("任务  %02d   /   %02d", g.at+1, len(cards)), 12, t.accent).Bold()
		label(c, l.Title, 26, t.ink).Bold()
	})
	ui.Box(c).Grow(1).FillWidth().Clip().Draw(func(p *ui.Painter, r ui.Rect) { g.scene(p, r, t) })
	ui.Column(c).Padding(18).FillWidth().Gap(12).Children(func() {
		ui.Column(c).FillWidth().Radius(15).Background(t.paper).Border(1, t.line).Padding(18).Gap(10).Children(func() {
			title := "小链的委托"
			color := t.accent
			if g.passed {
				title = "复习完成"
				if g.earned {
					title = "已完成    + 10 晶石"
				}
				color = t.green
			}
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				label(c, title, 14, color).Bold()
				space(c)
				if button(c, "guide", "本章示范", t.soft, t.accent, 27).Clicked() {
					g.guide = 1
					c.Invalidate()
				}
				if g.at > 0 && g.journey == nil {
					if button(c, "prev", "‹  上一关", t.bg, t.sub, 27).Clicked() {
						g.navigate(g.at - 1)
						c.Invalidate()
					}
				}
			})
			note(c, l.Task, t.ink)
			if g.mode != 2 && g.result != "" {
				ui.Row(c).FillWidth().Padding(11).Gap(10).Radius(8).Background(t.bg).Children(func() { label(c, "输出", 12, t.sub); label(c, g.result, 15, t.ink).Font("Consolas").Bold().Grow(1) })
			}
			if g.message != "" {
				note(c, g.message, t.green)
			} else if g.hint {
				note(c, l.Hint, t.accent)
			}
		})
	})
}
func (g *Game) finish(c *ui.Context, t palette) {
	title, desc := "航线终点", fmt.Sprintf("已点亮 %d / %d 关。回头补齐星图，或去实验室验证你的想法。", len(g.Done), len(cards))
	if g.journey != nil {
		title, desc = "远征成功", "带回一枚徽章。下次远征会优先复习错题。"
	}
	if g.page == 4 {
		title, desc = "回营补给", cards[g.at].Hint
	}
	ui.Column(c).Fill().Center().Gap(20).Children(func() {
		label(c, title, 28, t.ink).Bold()
		ui.Box(c).Size(400, 280).Draw(func(p *ui.Painter, r ui.Rect) { g.scene(p, r, t) })
		label(c, desc, 15, t.sub).MaxWidth(480)
		if button(c, "again", "返回学习航线", t.accent, t.paper, 42).Clicked() {
			i := g.At
			if g.journey == nil {
				for j, l := range cards {
					if !g.Done[l.Title] {
						i = j
						break
					}
				}
			}
			g.navigate(i)
			c.Invalidate()
		}
	})
}
