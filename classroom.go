package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

type classroom struct {
	challenge
	solution      string
	pin           int
	hintStep      int
	free, confirm bool
	frames        []device
	worker        chan string
}

func (g *Game) lessonAt(i int) {
	g.remember()
	g.legacy = false
	g.menu = false
	g.Classic = true
	g.navigate(i)
}
func (g *Game) key() string {
	if g.Classic {
		return "go/" + cards[g.at].Title
	}
	return "intro/" + outings[g.Stop].name
}
func (g *Game) remember() {
	if g.class.free && g.Adventures != nil && len(g.trail.code) < 32768 {
		g.Adventures[g.key()] = g.trail.code
	}
}
func (g *Game) startIsland(i int)  { g.setup(introPuzzle(i)) }
func (g *Game) startMission(i int) { g.setup(islandPuzzle(i)) }
func (g *Game) setup(p challenge) {
	p.start()
	g.class = classroom{challenge: p, solution: p.programs[0]}
	g.trail = trail{version: g.trail.version + 1}
	g.setCode(p.code())
}
func (g *Game) setCode(s string) {
	g.trail.edit(s)
	g.trail.hint = false
	g.class.hintStep = 0
	g.class.show = false
	g.class.frames = nil
	g.class.pin = 0
	g.class.confirm = false
}
func (g *Game) switchMode() {
	q := &g.class
	g.remember()
	q.free = !q.free
	if q.free {
		g.setCode(g.Adventures[g.key()])
	} else {
		q.scroll = true
		g.setCode(q.code())
		g.save()
	}
}
func (g *Game) resetLevel() {
	q := &g.class
	if q.free {
		g.setCode("")
		return
	}
	q.selected = -1
	q.scroll = true
	g.setCode(q.code())
}
func (g *Game) stepHint() {
	a, q := &g.trail, &g.class
	if q.hintStep >= 3 {
		q.hintStep = 0
		a.hint = false
		q.show = false
		q.pin = 0
		return
	}
	q.hintStep++
	a.hint = true
	q.pin = g.focusTile() + 1
	q.show = q.hintStep >= 3
}
func (g *Game) terrain() string {
	if g.Classic {
		return missions[g.at].terrain
	}
	return outings[g.Stop].terrain
}
func (g *Game) focusTile() int {
	if !g.Classic {
		for i, r := range g.terrain() {
			if r == '~' {
				return i
			}
		}
		return len(g.terrain()) - 1
	}
	for i, r := range g.terrain() {
		if !strings.ContainsRune(".*~", r) {
			return i
		}
	}
	return len(g.terrain()) - 1
}
func (g *Game) inspect(i int) {
	a, q := &g.trail, &g.class
	if i < 0 {
		return
	}
	if g.Classic || !q.free {
		q.pin = i + 1
		a.hint = true
		if q.hintStep == 0 {
			q.hintStep = 1
		}
		return
	}
	r := play(outings[g.Stop], a.code)
	pos := 0
	if len(r.steps) > 0 {
		pos = r.steps[len(r.steps)-1].to
	}
	if i == 0 {
		g.setCode("")
		return
	}
	if i <= pos {
		a.feedback = "这格已经走过了。可以撤一行，再画下一步。"
		return
	}
	if i == pos+2 && g.terrain()[pos+1] == '~' {
		a.append("jump()")
	} else {
		a.append(fmt.Sprintf("walk(%d)", i-pos))
	}
}
func (g *Game) playEvents(events []event) {
	a, q := &g.trail, &g.class
	a.dirty()
	q.confirm = false
	q.pin = 0
	a.run, q.frames = missions[g.at].simulate(g.at, events)
	a.playing = true
	a.start = time.Now()
	a.interval = beat >> g.Fast
}
func (g *Game) launch() {
	a, q := &g.trail, &g.class
	if a.playing {
		a.dirty()
		q.frames = nil
		return
	}
	g.remember()
	g.save()
	a.hint = false
	q.hintStep = 0
	if !q.free && q.selected < 0 {
		a.dirty()
		q.frames = nil
		q.pin = g.focusTile() + 1
		a.feedback = "先从下方挑一块代码放进空位，再点击运行。"
		return
	}
	if q.free && (countLines(a.code) > g.limit() || strings.TrimSpace(a.code) == "") {
		a.dirty()
		q.frames = nil
		a.feedback = fmt.Sprintf("写 1 到 %d 行就可以出发。空行和注释不计数。", g.limit())
		return
	}
	if !g.Classic {
		a.begin(g.Stop)
		a.interval = beat >> g.Fast
		q.pin = 0
		return
	}
	m := missions[g.at]
	for j := range 3 {
		if normalized(a.code) == normalized(script(g.at, j)) {
			// Controlled experiment: changing both letters also changes the hash,
			// but does not test the requested single-character edit.
			if g.at == 33 && j == 2 {
				a.dirty()
				q.frames = nil
				q.pin = g.focusTile() + 1
				a.feedback = "只改首字母，保留末尾的小写 o。"
				return
			}
			events := m.compiled(g.at, j)
			g.playEvents(events)
			return
		}
	}
	if !q.confirm {
		q.confirm = true
		return
	}
	q.confirm = false
	q.worker = make(chan string, 1)
	go func(src string, ch chan string) { ch <- runLocal(src) }(m.program(a.code), q.worker)
}
func (g *Game) poll(c *ui.Context) {
	q := &g.class
	if q.worker == nil {
		return
	}
	select {
	case s := <-q.worker:
		q.worker = nil
		events, err := missions[g.at].parse(s)
		if err != nil {
			g.trail.feedback = explainGo(err.Error())
			return
		}
		g.playEvents(events)
	default:
		c.After(80 * time.Millisecond)
	}
}
func explainGo(s string) string {
	for _, p := range [][2]string{
		{"undefined:", "有名字还没定义。检查大小写，第一次给变量赋值用 :=。"},
		{"declared and not used", "有变量创建后没用到。把变量交给最后的动作。"},
		{"syntax error", "检查括号和引号有没有成对，每个动作一行。"},
		{"cannot use", "传入的类型不对，检查数字外是否多写了引号。"},
		{"index out of range", "超出了背包范围。下标从 0 开始。"},
		{"division by zero", "除数不能是零。"},
	} {
		if strings.Contains(s, p[0]) {
			return p[1] + " " + shortText(strings.TrimPrefix(s, "# command-line-arguments\n"), 66)
		}
	}
	return shortText(s, 110)
}
func shortText(s string, n int) string {
	r := []rune(strings.Join(strings.Fields(s), " "))
	if len(r) > n {
		return string(r[:n]) + "…"
	}
	return string(r)
}
func (g *Game) stageLabel() string {
	if g.Classic {
		m := missions[g.at]
		return m.op + " · " + verbs[m.op]
	}
	return []string{
		"walk · 前进", "walk · 前进", "jump · 跳过一格", "walk / jump · 顺序执行",
		"fmt.Println · 输出文字", "Println · 先计算再输出", "steps · 变量", "= · 更新变量",
		"for range · 重复", "for · 循环组合", "waterAhead · 条件判断", "berryCount · 读取收获",
	}[g.Stop]
}
func (g *Game) describe() (badge, title, detail string) {
	a, q := &g.trail, &g.class
	if q.confirm {
		return "安全确认", "运行自己的 Go 代码", "将用本机 Go 环境编译并运行你的代码。请只运行信任的内容。"
	}
	if a.playing {
		s, f := a.pose()
		msg := s.action
		if f < 1 {
			msg = strings.TrimSuffix(msg, "，吃到草莓！")
		}
		if f < .72 && s.kind == "splash" {
			msg = "前面是水坑"
		}
		return "执行中", fmt.Sprintf("第 %d 行正在运行", s.line), msg
	}
	if a.won {
		return "通关啦", "到达终点！", a.feedback
	}
	if a.hint && q.hintStep > 0 {
		switch q.hintStep {
		case 1:
			if g.Classic {
				m := missions[g.at]
				return "提示 1/3", "先看岛上的标记位置", fmt.Sprintf("「%s」用来%s。结合左边标出的装置，想一想：%s", m.op, verbs[m.op], q.question)
			}
			return "提示 1/3", "先看场景与概念", outings[g.Stop].lesson
		case 2:
			if g.Classic {
				return "提示 2/3", "写法要点", cards[g.at].Hint
			}
			return "提示 2/3", "写法要点", outings[g.Stop].hint
		default:
			if q.free {
				return "提示 3/3", "参考标准写法", "点下方「带入标准写法」可以查看完整示范，再按自己的思路改写。"
			}
			return "提示 3/3", "标准写法已标绿", fmt.Sprintf("这一处标准写法是 %s。下方绿色选项已为你标出，选上后运行看看效果。", q.choices[0])
		}
	}
	if a.feedback != "" {
		return "再试一步", "小链停下来了", a.feedback
	}
	if q.free {
		return "自己写", g.stageLabel(), fmt.Sprintf("自由编写 Go 代码，只需 %d 行以内让小链完成目标。", g.limit())
	}
	return "引导思考", g.stageLabel(), q.question
}
func (g *Game) coach(c *ui.Context, t palette) {
	a, q := &g.trail, &g.class
	badge, title, msg := g.describe()
	fg, bg, edge, tagBg := toneTealInk, toneTealSoft, toneTealEdge, hue("#d7ede7")
	if a.won {
		fg, bg, edge, tagBg = toneGreenInk, toneGreenSoft, toneGreenEdge, hue("#d7edd2")
	} else if a.feedback != "" && !a.won || q.confirm {
		fg, bg, edge, tagBg = toneRedInk, toneRedSoft, toneRedEdge, hue("#f7d8d3")
	} else if a.hint && q.hintStep > 0 {
		fg, bg, edge, tagBg = toneAmberInk, toneAmberSoft, toneAmberEdge, hue("#f7e3b0")
	}
	_, winH := c.Size()
	coachPad, coachMaxH := float32(11), float32(76)
	if winH < 700 {
		coachPad, coachMaxH = 9, 58
	}
	ui.Column(c).FillWidth().Gap(5).Background(bg).Border(1.2, edge).Radius(12).Padding(coachPad).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Box(c).Radius(6).Background(tagBg).PaddingX(7).PaddingY(3).Children(func() {
				label(c, badge, 11, fg).Bold()
			})
			label(c, title, 14, fg).Bold().Grow(1).MinWidth(0)
			if !a.playing && !a.won && !q.confirm {
				text := "提示 1/3"
				switch q.hintStep {
				case 1:
					text = "再提示"
				case 2:
					text = "看答案"
				case 3:
					text = "收起"
				}
				e := ui.ButtonBase(c.Key("tip")).Label(text).Height(28).PaddingX(10).Radius(7).Border(1, edge).Cursor(ui.CursorPointer).Center()
				btnBg := tonePaper
				if e.Hovered() {
					btnBg = tagBg
				}
				e.Background(btnBg).Children(func() { label(c, text, 12, fg).FontWeight(600) })
				if e.Clicked() {
					g.stepHint()
					c.Invalidate()
				}
			}
		})
		ui.Scroll(c.Key(badge + title)).FillWidth().MaxHeight(coachMaxH).Children(func() { note(c, msg, fg) })
	})
}
