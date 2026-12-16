package main

import (
	"fmt"
	"image/png"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestEveryMission(t *testing.T) {
	g := openGame("")
	for i, m := range missions {
		t.Run(cards[i].Title, func(t *testing.T) {
			g.lessonAt(i)
			q := &g.class
			if q.selected != -1 || !strings.Contains(g.trail.code, "◇") {
				t.Fatalf("引导模式未留空位: %q", g.trail.code)
			}
			// Clicking Run before selecting a piece should give friendly guidance.
			g.launch()
			if g.trail.playing || g.trail.feedback == "" {
				t.Fatalf("未选代码就运行，缺少提示")
			}
			// Selecting each option must build valid code and simulate as expected.
			for j := range 3 {
				g.place(j)
				if g.trail.code != q.programs[j] {
					t.Fatalf("选项 %d 未填入对应程序", j)
				}
				events := m.compiled(i, j)
				r, f := m.simulate(i, events)
				if j == 0 && (r.problem != "" || len(r.steps) < 2 || len(f) != len(r.steps)) {
					t.Errorf("关 %d %s %s %#v", i+1, r.problem, q.solution, events)
				}
				if j > 0 && r.problem == "" && !(i == 33 && j == 2) {
					t.Errorf("非预期通关 %d %s %v", i+1, m.story, events)
				}
			}
			// Verify the controlled single-character edit check on mission 33.
			if i == 33 {
				g.place(2)
				g.launch()
				if g.trail.playing || !strings.Contains(g.trail.feedback, "小写 o") {
					t.Fatalf("第 34 关控制变量校验失效: %q", g.trail.feedback)
				}
			}
			// Verify 3-stage progressive hint flow.
			g.lessonAt(i)
			g.stepHint()
			if g.class.hintStep != 1 || g.class.pin == 0 || g.class.show {
				t.Fatalf("提示阶段 1 状态异常")
			}
			g.stepHint()
			if g.class.hintStep != 2 || g.class.show {
				t.Fatalf("提示阶段 2 状态异常")
			}
			g.stepHint()
			if g.class.hintStep != 3 || !g.class.show {
				t.Fatalf("提示阶段 3 未揭晓标准写法")
			}
			g.stepHint()
			if g.class.hintStep != 0 || g.trail.hint || g.class.show {
				t.Fatalf("收起提示状态异常")
			}
		})
	}
}

func TestIntroFixed(t *testing.T) {
	g := openGame("")
	for i, l := range outings {
		g.enter(i)
		q := &g.class
		if q.selected != -1 || !strings.Contains(g.trail.code, "◇") {
			t.Fatalf("莓果岛第 %d 关未留空位: %q", i+1, g.trail.code)
		}
		for j := range 3 {
			g.place(j)
			r := play(l, g.trail.code)
			if j == 0 && r.problem != "" {
				t.Errorf("莓果岛第 %d 关正确项失败: %s\n%s", i+1, r.problem, g.trail.code)
			}
			if j > 0 && r.problem == "" {
				t.Errorf("莓果岛第 %d 关干扰项 %d 意外通关:\n%s", i+1, j, g.trail.code)
			}
		}
	}
}

func TestFreeModeLineLimit(t *testing.T) {
	g := openGame("")
	g.enter(0)
	g.switchMode()
	// Comments and blank lines should not count toward the limit.
	g.setCode("// 先走一步\n\nwalk(1)\n/* 再走一步 */\nwalk(1)\n")
	if n := countLines(g.trail.code); n != 2 {
		t.Fatalf("空行或注释被错误计数: %d", n)
	}
	g.launch()
	if !g.trail.playing {
		t.Fatalf("合法自由代码未运行: %s", g.trail.feedback)
	}
	// Exceeding limit should be rejected cleanly.
	var many strings.Builder
	for range g.limit() + 2 {
		many.WriteString("walk(1)\n")
	}
	g.setCode(many.String())
	g.launch()
	if g.trail.playing || !strings.Contains(g.trail.feedback, "空行和注释不计数") {
		t.Fatalf("超出行数上限未被拦截: %q", g.trail.feedback)
	}
}

func TestInteractionShots(t *testing.T) {
	if os.Getenv("SHOT") == "" {
		t.Skip()
	}
	for _, spec := range []struct {
		i, w, h int
		name    string
		hint    int
		pick    int
		run     bool
	}{
		{1, 1320, 810, "bridge", 0, -1, false},
		{1, 1320, 810, "bridge_hint", 1, -1, false},
		{3, 1100, 670, "shortbridge", 0, 1, true},
		{10, 1050, 640, "coins", 0, 0, true},
		{34, 1280, 760, "cargo", 0, 0, true},
		{52, 1200, 740, "double", 0, 0, true},
		{47, 1020, 630, "merkle", 0, 0, true},
		{75, 1290, 780, "mine", 0, -1, false},
		{70, 1270, 760, "reorg", 0, 0, true},
		{77, 990, 630, "final", 3, -1, false},
	} {
		g := openGame("")
		g.lessonAt(spec.i)
		for range spec.hint {
			g.stepHint()
		}
		if spec.pick >= 0 {
			g.place(spec.pick)
		}
		if spec.run {
			g.playEvents(missions[spec.i].compiled(spec.i, spec.pick))
			g.trail.start = time.Now().Add(-100 * beat)
		}
		tt := ui.NewTester(g.view, spec.w, spec.h)
		tt.Frame()
		f, err := os.Create("dist/" + spec.name + ".png")
		if err != nil {
			t.Fatal(err)
		}
		if err = png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
}

func TestCompiledActions(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	for _, i := range []int{0, 3, 75} {
		m := missions[i]
		s := runLocal(m.program(script(i, 0)))
		es, err := m.parse(s)
		if err != nil {
			t.Fatal(i, s, err)
		}
		r, _ := m.simulate(i, es)
		if r.problem != "" {
			t.Fatal(fmt.Sprint(i, s, r.problem))
		}
	}
}

func TestPlayableGoPrograms(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	// Compile the exact learner-visible bodies together and replay the actual
	// action values through each map, independently of the offline fast path.
	var b strings.Builder
	b.WriteString(`package main
import("fmt";"encoding/hex";"encoding/binary";"crypto/sha256";"crypto/ed25519";"sync";"context")
func walk(n int){fmt.Println("@step 1 walk",n)}
func jump(){fmt.Println("@step 1 jump")}
`)
	for op := range verbs {
		if op != "walk" && op != "fmt.Println" {
			fmt.Fprintf(&b, "func %s(v ...any){ fmt.Print(\"@step 1 %s \");fmt.Println(v...) }\n", op, op)
		}
	}
	for i := range cards {
		fmt.Fprintf(&b, "func mission%d(){\n//line mission%d.go:1\n%s\n}\n", i, i+1, script(i, 0))
	}
	b.WriteString("func main(){\n")
	for i := range cards {
		fmt.Fprintf(&b, "fmt.Println(\"#\");mission%d()\n", i)
	}
	b.WriteString("}")
	out := runLocal(b.String())
	chunks := strings.Split(strings.ReplaceAll(out, "\r", ""), "#\n")
	if len(chunks) != len(cards)+1 {
		t.Fatalf("编译或回放失败 %d %s", len(chunks), shortText(out, 800))
	}
	for i, m := range missions {
		es, e := m.parse(chunks[i+1])
		if e != nil {
			t.Fatal(i, e)
		}
		r, _ := m.simulate(i, es)
		if r.problem != "" {
			t.Error(i+1, r.problem, es)
		}
	}
}
