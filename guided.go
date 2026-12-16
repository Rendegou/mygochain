package main

import (
	_ "embed"
	"fmt"
	"math/rand/v2"
	"strings"

	"github.com/egoist/mygo/ui"
)

//go:embed courses/prompts.txt
var promptData string
var prompts []string

func init() {
	for _, s := range strings.Split(promptData, "\n") {
		s = strings.TrimSpace(s)
		if s != "" && s[0] != '#' {
			prompts = append(prompts, s)
		}
	}
	if len(prompts) != len(outings)+len(runs) {
		panic("引导问题数量与地图不一致")
	}
}

type challenge struct {
	line, selected    int
	before, after     string
	question          string
	choices, programs [3]string
	order             []int
	scroll, show      bool
}

// The exercise owns one small decision. The surrounding code is immutable.
func introPuzzle(i int) challenge {
	data := []struct {
		row   int
		words [3]string
	}{
		{0, [3]string{"2", "1", "3"}},
		{0, [3]string{"4", "3", "5"}},
		{1, [3]string{"jump()", "walk(1)", "walk(2)"}},
		{2, [3]string{"2", "1", "3"}},
		{0, [3]string{`"Peach"`, "23", "1 + 2"}},
		{0, [3]string{"2 + 3", `"2 + 3"`, "3 - 2"}},
		{0, [3]string{"3", "1", "2"}},
		{2, [3]string{"+", "-", "*"}},
		{0, [3]string{"3", "2", "4"}},
		{2, [3]string{"jump()", "walk(1)", "walk(2)"}},
		{2, [3]string{"jump()", "walk(1)", "walk(2)"}},
		{4, [3]string{"berryCount()", "0", "2"}},
	}[i]
	l := outings[i]
	lines := strings.Split(l.solution, "\n")
	a, b, _ := strings.Cut(lines[data.row], data.words[0])
	p := challenge{line: data.row, before: a, after: b, choices: data.words, question: prompts[i]}
	for j, word := range p.choices {
		lines[p.line] = a + word + b
		p.programs[j] = strings.Join(lines, "\n")
	}
	return p
}

func islandPuzzle(i int) challenge {
	l := cards[i]
	mask := l.Lines("SLOT")
	row := strings.Count(strings.Split(mask, "SLOT")[0], "\n")
	p := challenge{line: row, question: prompts[len(outings)+i]}
	for j, opt := range l.Options {
		p.programs[j] = script(i, j)
		line := strings.Split(p.programs[j], "\n")[row]
		if i == 21 && j == 0 {
			line = strings.Replace(line, "for _,", "for i,", 1)
		}
		a, b, ok := strings.Cut(line, opt)
		if !ok {
			// gofmt may compress arithmetic inside an argument list.
			a, b, ok = strings.Cut(line, strings.ReplaceAll(opt, " ", ""))
			if !ok {
				a = ""
				b = ""
				opt = strings.TrimSpace(line)
			}
		}
		if j == 0 {
			p.before = a
			p.after = b
		}
		p.choices[j] = opt
	}
	// Isolate a single operator where the operands are already supplied.
	if i == 10 {
		p.before = "pay(price "
		p.after = " 3)"
		p.choices = [3]string{"*", "+", "/"}
	}
	return p
}

func (p *challenge) start() {
	p.selected = -1
	p.scroll = true
	p.show = false
	p.order = rand.Perm(3)
}

func (p challenge) code() string {
	if p.selected >= 0 {
		return p.programs[p.selected]
	}
	lines := strings.Split(p.programs[0], "\n")
	lines[p.line] = p.before + "◇" + p.after
	return strings.Join(lines, "\n")
}

func (g *Game) place(j int) {
	q := &g.class
	q.selected = j
	q.scroll = true
	g.setCode(q.code())
}

func (g *Game) puzzlePanel(c *ui.Context, t palette) {
	a, q := &g.trail, &g.class
	if a.won {
		a.trace(c, t)
		return
	}
	ui.Scroll(c.Key(fmt.Sprintf("guided%d", a.version))).FillWidth().Grow(1).MinHeight(72).Radius(14).Background(toneCodeBg).Border(1, toneBorder).Padding(10).Gap(4).Children(func() {
		for i, line := range strings.Split(a.code, "\n") {
			hot := i == q.line
			rowBg := toneCodeBg
			if hot {
				if q.selected >= 0 {
					rowBg = toneTealSoft
				} else {
					rowBg = toneAmberSoft
				}
			}
			row := ui.Row(c).FillWidth().Gap(8).PaddingX(8).PaddingY(4).Radius(8).Background(rowBg).AlignItems(ui.Center).Children(func() {
				numCol := toneMuted
				if hot {
					numCol = toneAmberInk
					if q.selected >= 0 {
						numCol = toneTealInk
					}
				}
				label(c, fmt.Sprintf("%02d", i+1), 12, numCol).Font("Consolas").Bold()
				if !hot {
					label(c, strings.ReplaceAll(line, "\t", "  "), 14.5, toneInk).Font("Consolas").LineHeight(1.42).MinWidth(0).Grow(1)
					return
				}
				ui.Row(c).Wrap().Gap(3).AlignItems(ui.Center).Grow(1).MinWidth(0).Children(func() {
					if q.before != "" {
						label(c, strings.ReplaceAll(q.before, "\t", "  "), 15, toneInk).Font("Consolas")
					}
					text := "?"
					slotBg, slotEdge, slotFg := hue("#fff0c2"), hue("#d49422"), toneAmberInk
					padX := float32(13)
					if q.selected >= 0 {
						text = q.choices[q.selected]
						slotBg, slotEdge, slotFg = hue("#d9f0ea"), tonePrimary, toneTealInk
						padX = 9
					}
					e := ui.ButtonBase(c.Key("hole")).Label("关键代码").Cursor(ui.CursorPointer).Radius(7).Background(slotBg).Border(1.5, slotEdge).PaddingX(padX).PaddingY(4).Center()
					e.Children(func() { label(c, text, 15, slotFg).Font("Consolas").Bold() })
					if e.Clicked() {
						if q.hintStep == 0 {
							g.stepHint()
						} else {
							q.pin = g.focusTile() + 1
						}
						c.Invalidate()
					}
					if q.after != "" {
						label(c, q.after, 15, toneInk).Font("Consolas")
					}
				})
			})
			if hot && q.scroll {
				row.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollCenter})
				q.scroll = false
			}
		}
	})

	maxLen := 0
	for _, w := range q.choices {
		if n := len([]rune(w)); n > maxLen {
			maxLen = n
		}
	}
	_, winH := c.Size()
	compact := winH < 700
	renderChoice := func(pos, j int, stacked bool) {
		bg, fg, edge := tonePaper, toneInk, toneBorder
		tagBg, tagFg := toneSand, toneSub
		if q.selected == j {
			bg, fg, edge = toneTealSoft, toneTealInk, tonePrimary
			tagBg, tagFg = tonePrimary, tonePaper
		}
		if q.show && j == 0 {
			bg, fg, edge = toneGreenSoft, toneGreenInk, toneGreen
			tagBg, tagFg = toneGreen, tonePaper
		}
		word := q.choices[j]
		minH, padY := float32(38), float32(5)
		if stacked && compact {
			minH, padY = 33, 3
		}
		e := ui.ButtonBase(c.Key(fmt.Sprint("code", j))).Label(word).MinHeight(minH).Border(1.2, edge).Radius(10).Cursor(ui.CursorPointer).PaddingX(10).PaddingY(padY)
		if stacked {
			e.FillWidth()
		} else {
			e.Grow(1)
		}
		if e.Hovered() && q.selected != j {
			bg = toneSand
		}
		e.Background(bg).Children(func() {
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(20, 20).Radius(6).Background(tagBg).Center().Children(func() {
					label(c, string(rune('A'+pos)), 11, tagFg).Bold()
				})
				label(c, word, 14, fg).Font("Consolas").Bold().Grow(1).MinWidth(0)
				if q.selected == j {
					label(c, "✓", 13, tonePrimary).Bold()
				} else if q.show && j == 0 {
					label(c, "推荐", 11, toneGreenInk).Bold()
				}
			})
		})
		if e.Clicked() {
			g.place(j)
			c.Invalidate()
		}
	}

	if !compact {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			tip := "挑一块代码放入空位"
			if q.selected >= 0 {
				tip = "已填入空位，点下方「运行」看小链执行"
			}
			label(c, tip, 12, toneSub).FontWeight(600)
		})
	}
	if maxLen > 12 {
		gap := float32(6)
		if compact {
			gap = 4
		}
		ui.Column(c).FillWidth().Gap(gap).Children(func() {
			for pos, j := range q.order {
				renderChoice(pos, j, true)
			}
		})
	} else {
		ui.Row(c).FillWidth().Gap(7).Children(func() {
			for pos, j := range q.order {
				renderChoice(pos, j, false)
			}
		})
	}
}
