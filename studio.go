package main

import (
	"context"
	"fmt"
	"github.com/egoist/mygo/ui"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func (g *Game) studio(c *ui.Context, t palette) {
	l := cards[g.at]
	ui.Row(c).FillWidth().Height(32).AlignItems(ui.Center).Children(func() {
		label(c, "Go 工作室", 18, t.ink).Bold()
		space(c)
		label(c, "●   本地", 12, t.green)
	})
	ui.Row(c).FillWidth().Padding(4).Radius(11).Gap(3).Background(t.bg).Children(func() {
		for i, name := range []string{"拼代码", "自己填", "自由写"} {
			bg, fg := t.bg, t.sub
			if g.mode == i {
				bg, fg = t.paper, t.accent
			}
			if button(c, name, name, bg, fg, 32).Grow(1).Clicked() && i != g.mode && g.program == nil {
				if g.mode == 2 {
					g.Drafts[l.Title] = g.editor
					g.save()
				}
				g.mode = i
				g.reveal = true
				g.result = ""
				g.message = ""
				if i == 2 {
					g.editor = g.Drafts[l.Title]
					if g.editor == "" {
						answer := "/* 在这里写 */"
						if g.input != "" {
							answer = g.input
						} else if g.pick >= 0 {
							answer = l.Options[g.pick]
						}
						g.editor = l.Source("PLACE_HERE")
						g.editor = strings.Replace(g.editor, "PLACE_HERE", answer, 1)
					}
				} else if g.passed {
					g.result = runs[g.at][0]()
					g.message = l.Why
				}
				c.Invalidate()
			}
		}
	})
	if g.mode == 2 {
		g.free(c, t)
		return
	}
	ui.Scroll(c.Key(fmt.Sprintf("lesson%d/%d", g.at, g.mode))).Grow(1).FillWidth().Gap(14).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			label(c, "main.go", 14, t.ink).Font("Consolas").Bold()
			space(c)
			label(c, "主函数片段", 12, t.sub)
		})
		answer := ""
		if g.pick >= 0 {
			answer = l.Options[g.pick]
		}
		if g.mode == 1 {
			answer = g.input
		}
		if g.passed {
			answer = l.Options[0]
		}
		code := g.snippet
		_, h := c.Size()
		ui.Scroll(c.Key("snippet")).FillWidth().MaxHeight(max(150, h-510)).Background(t.bg).Radius(12).Padding(13).Gap(6).Children(func() {
			for i, line := range strings.Split(code, "\n") {
				hot := strings.Contains(line, "SLOT")
				color := t.ink
				if hot {
					color = t.accent
					if answer == "" {
						answer = "  ▢  "
					}
					line = strings.Replace(line, "SLOT", answer, 1)
				}
				ui.Row(c).FillWidth().Gap(11).Children(func() {
					label(c, fmt.Sprintf("%02d", i+1), 12, t.sub).Font("Consolas")
					el := label(c, line, 14, color).Font("Consolas").LineHeight(1.48).Grow(1).MinWidth(0)
					if hot {
						el.Bold()
						if g.reveal {
							el.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollCenter})
							g.reveal = false
						}
					}
				})
			}
		})
		if g.passed {
			label(c, "✓   代码已通过", 15, t.green).Bold()
			note(c, "想知道改一个数字会怎样？切到「自由写」，改一处再运行看看。", t.sub)
			if button(c, "challenge", "挑战本章整句拼装  →", t.soft, t.accent, 38).FillWidth().Clicked() {
				g.page = 5
				g.work.open(g.chapter())
				c.Invalidate()
			}
		} else if g.mode == 0 {
			label(c, "挑一块，放进空位", 14, t.ink).Bold()
			for pos, j := range g.order {
				fg, bg, edge := t.ink, t.paper, t.line
				if g.pick == j {
					fg, bg, edge = t.accent, t.soft, t.accent
				}
				opt := l.Options[j]
				e := ui.ButtonBase(c.Key("opt"+fmt.Sprint(pos))).Label(opt).FillWidth().Padding(12).Radius(11).Cursor(ui.CursorPointer).Border(1, edge)
				if e.Hovered() {
					bg = t.soft
				}
				e.Background(bg).Children(func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Children(func() {
						label(c, string(rune('A'+pos)), 12, t.sub).Bold()
						label(c, opt, 15, fg).Font("Consolas").Grow(1).MinWidth(0).LineHeight(1.4).Bold()
						if g.pick == j {
							label(c, "✓", 15, t.accent)
						}
					})
				})
				if e.Clicked() {
					g.pick = j
					g.reveal = true
					g.message = ""
					g.result = ""
					c.Invalidate()
				}
			}
			note(c, "点另一块就能替换。先猜猜小链会说什么，再运行。", t.sub)
		} else {
			label(c, "试着凭记忆写出来", 14, t.ink).Bold()
			ui.TextInput(c.Key(g.at), &g.input).FillWidth().Height(46).Font("Consolas").Placeholder("只写空位里的代码")
			note(c, "可切回拼代码查看选项。这里练习本关写法，其他解法请用自由写。", t.sub)
		}
		if !g.passed {
			s := "给我一点提示"
			if g.hint {
				s = "收起提示"
			}
			if button(c, "hint", s, t.bg, t.accent, 34).Clicked() {
				g.hint = !g.hint
				g.message = ""
				g.guide = 0
				g.list = false
				c.Invalidate()
			}
		}
	})
	title := "▶    运行代码"
	if g.passed {
		title = "下一关    →"
		if len(g.journey) == 1 || g.at == len(cards)-1 && g.journey == nil {
			title = "查看成果    →"
		}
	}
	if button(c, "run", title, t.accent, t.paper, 48).FillWidth().Clicked() {
		if g.passed {
			g.next()
		} else {
			g.attempt()
		}
		c.Invalidate()
	}
}
func (g *Game) free(c *ui.Context, t palette) {
	title := cards[g.at].Title
	ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
		label(c, "main.go", 13, t.sub)
		space(c)
		if button(c, "draft", "保存草稿", t.bg, t.accent, 30).Clicked() {
			g.Drafts[title] = g.editor
			g.save()
			g.result = "本关草稿已保存"
			c.Invalidate()
		}
	})
	ui.TextArea(c.Key("src"+title), &g.editor).FillWidth().Grow(1).Font("Consolas").FontSize(14)
	if g.result != "" {
		ui.Scroll(c).FillWidth().Height(102).Padding(8).Background(t.bg).Radius(8).Children(func() { label(c, g.result, 13, t.ink).Font("Consolas").FillWidth() })
	}
	note(c, "这会在你的电脑上编译并执行代码。只运行自己信任的内容。自由实验不计分。", t.sub)
	text := "▶   本机运行 Go"
	if g.program != nil {
		text = "正在编译运行…"
	}
	if button(c, "go", text, t.accent, t.paper, 46).FillWidth().Disabled(g.program != nil).Clicked() && g.program == nil {
		g.Drafts[title] = g.editor
		g.save()
		g.result = ""
		g.programAt = g.at
		g.program = make(chan string, 1)
		go func(src string, ch chan string) { ch <- runLocal(src) }(g.editor, g.program)
		c.Invalidate()
	}
}

// Explicit local programming mode. Only the learner's own editor buffer enters here.
type limited struct{ strings.Builder }

func (b *limited) Write(p []byte) (int, error) {
	if left := 4096 - b.Len(); left > 0 {
		b.Builder.Write(p[:min(len(p), left)])
	}
	return len(p), nil
}
func runLocal(source string) string {
	dir, e := os.MkdirTemp("", "arc-go-")
	if e != nil {
		return e.Error()
	}
	defer os.RemoveAll(dir)
	if e = os.WriteFile(filepath.Join(dir, "main.go"), []byte(source), 0600); e != nil {
		return e.Error()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	run := func(name string, args ...string) string {
		cmd := exec.CommandContext(ctx, name, args...)
		cmd.Dir = dir
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		cmd.Env = append(os.Environ(), "GOWORK=off", "GOPROXY=off", "GOTOOLCHAIN=local")
		var log limited
		cmd.Stdout = &log
		cmd.Stderr = &log
		if err := cmd.Run(); err != nil {
			if ctx.Err() != nil {
				return "已停止，运行超时。检查循环有没有出口。"
			}
			return log.String() + "\n" + err.Error()
		}
		return log.String()
	}
	if _, e = exec.LookPath("go"); e != nil {
		return "需要安装 Go 并加入 PATH。拼代码和自己填可离线使用。"
	}
	if out := run("go", "build", "-o", "exercise.exe", "main.go"); out != "" {
		return out
	}
	ctx, cancel = context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	out := run(filepath.Join(dir, "exercise.exe"))
	if out == "" {
		return "运行结束，没有输出。试试 fmt.Println。"
	}
	return out
}
