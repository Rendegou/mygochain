package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"github.com/egoist/mygo/ui"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
)

//go:embed courses/workshop.json
var workshopData []byte

// Workshop packs are plain data. Their text never enters the compiler.
type Puzzle struct {
	Title, Task, Why, Output string
	Pieces                   []string
}
type Workshop struct {
	cards         []Puzzle
	at            int
	order, chosen []int
	tip, notice   string
}

func parsePack(b []byte) ([]Puzzle, error) {
	var list []Puzzle
	if err := json.Unmarshal(b, &list); err != nil {
		return nil, err
	}
	if len(list) == 0 || len(list) > 200 {
		return nil, fmt.Errorf("每包需要 1 到 200 题")
	}
	for i, p := range list {
		if p.Title == "" || p.Task == "" || p.Why == "" || len(p.Pieces) < 2 || len(p.Pieces) > 24 || len(strings.Join(p.Pieces, "")) > 1000 {
			return nil, fmt.Errorf("第 %d 题格式不正确", i+1)
		}
		for _, part := range p.Pieces {
			if strings.TrimSpace(part) == "" {
				return nil, fmt.Errorf("第 %d 题存在空积木", i+1)
			}
		}
	}
	return list, nil
}
func (w *Workshop) open(i int) {
	if w.cards == nil {
		var e error
		w.cards, e = parsePack(workshopData)
		if e != nil {
			panic(e)
		}
		exe, _ := os.Executable()
		files, _ := filepath.Glob(filepath.Join(filepath.Dir(exe), "packs", "*.json"))
		for _, f := range files {
			info, err := os.Stat(f)
			if err != nil || info.Size() > 1<<20 {
				w.notice = "已跳过过大的扩展包"
				continue
			}
			b, err := os.ReadFile(f)
			items, e := parsePack(b)
			if err != nil || e != nil {
				w.notice = "无法载入 " + filepath.Base(f)
				continue
			}
			w.cards = append(w.cards, items...)
		}
	}
	w.at = (i + len(w.cards)) % len(w.cards)
	w.tip = ""
	w.chosen = nil
	w.order = rand.Perm(len(w.cards[w.at].Pieces))
}
func (w *Workshop) choose(i int) {
	p := w.cards[w.at]
	if len(w.chosen) >= len(p.Pieces) {
		return
	}
	for _, j := range w.chosen {
		if i == j {
			return
		}
	}
	if strings.TrimSpace(p.Pieces[i]) != strings.TrimSpace(p.Pieces[len(w.chosen)]) {
		w.tip = "「" + strings.TrimSpace(p.Pieces[i]) + "」还没轮到。已拼好的部分会保留。"
		return
	}
	w.chosen = append(w.chosen, i)
	w.tip = ""
}
func (g *Game) workshop(c *ui.Context, t palette) {
	w := &g.work
	p := w.cards[w.at]
	n := len(w.chosen)
	done := n == len(p.Pieces)
	act := func(s string, f func()) {
		if button(c, s, s, t.soft, t.accent, 34).Clicked() {
			f()
			c.Invalidate()
		}
	}
	ui.Scroll(c.Key(fmt.Sprintf("puzzle%d", w.at))).Fill().Padding(26).Gap(17).Children(func() {
		ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
			label(c, fmt.Sprintf("拼装工坊     %02d / %02d", w.at+1, len(w.cards)), 17, t.accent).Bold()
			space(c)
			act("上一题", func() { w.open(w.at - 1) })
			act("下一题", func() { w.open(w.at + 1) })
			act("返回课堂", func() { g.page = 0 })
		})
		if w.notice != "" {
			note(c, w.notice, t.sub)
		}
		label(c, p.Title, 24, t.ink).Bold()
		note(c, p.Task, t.sub)
		ui.Column(c).FillWidth().Padding(20).Gap(16).Radius(16).Background(t.paper).Children(func() {
			ui.Row(c).FillWidth().Children(func() {
				label(c, "组装区", 13, t.sub)
				space(c)
				label(c, fmt.Sprintf("%d / %d", n, len(p.Pieces)), 14, t.accent)
			})
			code := strings.Join(p.Pieces[:n], "")
			if !done {
				code += " ▢"
			}
			label(c, code, 19, t.ink).Font("Consolas").FillWidth().LineHeight(1.55)
			if done {
				label(c, "参考结果     "+p.Output, 16, t.green).Bold().FillWidth()
				note(c, p.Why, t.ink)
			}
		})
		if done {
			if button(c, "nextPuzzle", "继续拼装    →", t.accent, t.paper, 44).Clicked() {
				w.open(w.at + 1)
				c.Invalidate()
			}
			return
		}
		label(c, "按书写顺序点击积木", 14, t.ink).Bold()
		ui.Row(c).FillWidth().Wrap().Gap(10).Children(func() {
			for _, i := range w.order {
				used := false
				for _, j := range w.chosen {
					if i == j {
						used = true
					}
				}
				fg, bg := t.ink, t.paper
				if used {
					fg, bg = t.sub.Alpha(.4), t.frame
				}
				if button(c, fmt.Sprintf("piece%d", i), strings.TrimSpace(p.Pieces[i]), bg, fg, 44).Border(1, t.line).Disabled(used).Clicked() && !used {
					w.choose(i)
					c.Invalidate()
				}
			}
		})
		if w.tip != "" {
			note(c, w.tip, t.accent)
		}
		ui.Row(c).Gap(12).Children(func() {
			act("提示下一块", func() { w.tip = "找一找  " + strings.TrimSpace(p.Pieces[len(w.chosen)]) })
			act("重新洗牌", func() { w.open(w.at) })
		})
	})
}
