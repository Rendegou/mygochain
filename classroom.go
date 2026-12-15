package main

import (
	"arcchain/internal/lesson"
	"fmt"
	"github.com/egoist/mygo/ui"
	"strings"
	"time"
)

// The lesson editor accepts complete function bodies. Known versions are
// precompiled. New programs only run after an explicit local execution request.
type classroom struct {
	body, last, output, reason string
	version                    int
	hint, confirm, passed, ran bool
	worker                     chan string
	launch                     time.Time
}

func (c *classroom) change(s string) {
	*c = classroom{body: s, last: s, version: c.version + 1}
}
func (g *Game) lessonAt(i int) {
	g.legacy = false
	g.menu = false
	g.Classic = true
	g.navigate(i)
}
func (g *Game) grade(out string, variant int) {
	q := &g.class
	l := cards[g.at]
	q.reason = l.Hint
	q.output = strings.TrimSuffix(strings.ReplaceAll(out, "\r\n", "\n"), "\n")
	q.ran = true
	q.launch = time.Now()
	q.passed = variant == 0 || variant < 0 && q.output == runs[g.at][0]()
	if q.passed {
		g.Done[l.Title] = true
		q.reason = l.Why
		if variant < 0 {
			q.reason = "输出与目标一致。还要检查换一组数据时是否成立。" + q.reason
		}
	} else {
		g.Review[l.Title] = true
		if q.output == runs[g.at][0]() {
			q.reason = "输出恰好相同，但这次要按任务指定的方式改。" + l.Hint
		}
	}
	g.save()
}
func (g *Game) tryBody() {
	q := &g.class
	l := cards[g.at]
	for j, opt := range l.Options {
		if normalized(q.body) == normalized(l.Lines(opt)) {
			g.grade(runs[g.at][j](), j)
			return
		}
	}
	if !q.confirm {
		q.confirm = true
		return
	}
	q.confirm = false
	q.worker = make(chan string, 1)
	go func(src string, ch chan string) { ch <- runLocal(src) }(lesson.Program(q.body), q.worker)
}
func (g *Game) classView(c *ui.Context) {
	q := &g.class
	l := cards[g.at]
	t := themes[0]
	if q.worker != nil {
		select {
		case out := <-q.worker:
			q.worker = nil
			g.grade(out, -1)
		default:
			c.After(time.Millisecond * 100)
		}
	}
	w, h := c.Size()
	gap := float32(16)
	if h < 710 {
		gap = 10
	}
	ui.Column(c).Fill().Padding(20).Gap(16).Background(hue("#f3f6f5")).Children(func() {
		ui.Row(c).FillWidth().Height(38).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Box(c).Size(38, 38).Draw(logo)
			label(c, "ArcChain", 19, t.ink).Bold()
			space(c)
			if button(c, "menu", "课程目录", t.paper, t.sub, 35).Disabled(q.worker != nil).Clicked() {
				g.menu = true
				c.Invalidate()
			}
		})
		ui.Row(c).FillWidth().Grow(1).Gap(18).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).FillHeight().Radius(22).Background(t.paper).Clip().Children(func() {
				stage := ui.ButtonBase(c.Key("world")).FillWidth().Grow(1).Label("听小链解释").Cursor(ui.CursorPointer)
				stage.Draw(func(p *ui.Painter, r ui.Rect) {
					p.Clip(r, 22, func() {
						tmp := Game{Stop: 0}
						speech := "改好代码，我来读！"
						if q.ran {
							speech = q.output
							if speech == "" {
								speech = "没有内容"
							}
						}
						if q.hint && !q.ran {
							speech = "我把提示写在下面啦"
						}
						tmp.trail.run.steps = []step{{kind: "say", speech: speech}}
						if q.passed {
							tmp.trail.run.steps = []step{{from: 0, to: 1, kind: "walk", speech: speech}, {from: 1, to: 2, kind: "walk", speech: speech}}
							dur := time.Since(q.launch)
							tmp.trail.start = q.launch
							if dur < 2*beat {
								tmp.trail.playing = true
								tmp.trail.index = int(dur / beat)
								p.After(time.Second / 30)
							} else {
								tmp.trail.won = true
							}
						}
						tmp.meadow(p, r)
					})
				})
				if stage.Clicked() {
					q.hint = !q.hint
					c.Invalidate()
				}
				ui.Column(c).FillWidth().Padding(18).Gap(9).Children(func() {
					title := "小链的任务"
					body := l.Task
					if q.hint {
						title = "想一想"
						body = l.Hint
					}
					if q.ran {
						title = "再试一次"
						body = q.reason
						if q.passed {
							title = "目标达成"
						}
					}
					label(c, title, 16, t.green).Bold()
					note(c, body, t.ink)
					if q.ran {
						out := q.output
						if out == "" {
							out = "（空行）"
						}
						ui.Scroll(c.Key("output")).FillWidth().MaxHeight(90).Background(t.bg).Padding(9).Radius(9).Children(func() { label(c, "实际输出   "+out, 14, t.ink).FillWidth() })
					}
				})
			})
			ui.Column(c).FillHeight().Width(min(560, max(410, w*.42))).Background(t.paper).Radius(22).Gap(gap).Padding(20).Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
					label(c, fmt.Sprintf("%s    ·    %d / %d", l.Island, g.at+1, len(cards)), 13, t.green).Bold()
					space(c)
					if g.at > 0 && button(c, "previous", "上一关", t.bg, t.sub, 30).Disabled(q.worker != nil).Clicked() {
						g.lessonAt(g.at - 1)
						c.Invalidate()
						return
					}
				})
				label(c, l.Title, 23, t.ink).Bold()
				note(c, "运行下面的程序，看看小链读出了什么。改动代码，让它说出目标结果。", t.sub)
				label(c, "目标输出    "+runs[g.at][0](), 15, t.green).Bold().FillWidth()
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(7).Children(func() {
					label(c, "Go 主函数", 14, t.ink).Bold()
					space(c)
					if button(c, "hint", "提示", t.soft, t.accent, 30).Clicked() {
						q.hint = !q.hint
						c.Invalidate()
					}
					if button(c, "reset", "重置", t.bg, t.sub, 30).Disabled(q.worker != nil).Clicked() {
						q.change(l.Lines(l.Options[1]))
						c.Invalidate()
					}
				})
				ui.TextArea(c.Key(fmt.Sprintf("go%d-%d", g.at, q.version)), &q.body).Font("Consolas").FontSize(16).FillWidth().Grow(1).Background(hue("#f4f9f8")).Border(1, t.line).Radius(12).Padding(13).Disabled(q.worker != nil)
				if q.body != q.last {
					q.last = q.body
					q.confirm = false
					q.ran = false
					q.passed = false
					c.Invalidate()
				}
				if q.confirm {
					note(c, "这段新写法需要本机 Go。继续会用你的账户权限执行，请确认代码来自你自己。", t.sub)
				}
				ui.Row(c).FillWidth().Gap(7).Children(func() {
					s := "▶    运行"
					if q.confirm {
						s = "确认在本机运行"
					}
					if q.worker != nil {
						s = "正在编译…"
					}
					if button(c, "execute", s, hue("#167963"), t.paper, 48).Grow(1).Disabled(q.worker != nil).Clicked() {
						g.tryBody()
						c.Invalidate()
					}
					if q.passed {
						title := "下一关   →"
						if g.at == len(cards)-1 {
							title = "回到目录"
						}
						if button(c, "goNext", title, t.soft, t.accent, 48).Grow(1).Clicked() {
							if g.at == len(cards)-1 {
								g.menu = true
							} else {
								g.lessonAt(g.at + 1)
							}
							c.Invalidate()
						}
					}
				})
			})
		})
	})
}
