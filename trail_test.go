package main

import (
	"github.com/egoist/mygo/ui"
	"image/png"
	"os"
	"testing"
	"time"
)

func TestOutings(t *testing.T) {
	for i, l := range outings {
		if r := play(l, l.solution); r.problem != "" {
			t.Errorf("关卡 %d %s", i+1, r.problem)
		}
		if play(l, l.seed).problem == "" {
			t.Errorf("%d starter solves itself", i)
		}
	}
	for _, src := range []string{"走(2)", "走(1)\n走(1)", "走(4/2)", "n := 2; 走(n)", "for range 2 { 走(1) }"} {
		if r := play(outings[0], src); r.problem != "" {
			t.Error(src, r.problem)
		}
	}
	for _, src := range []string{"走(0)", "走(3)", "走(-1)", "走(1/0)", "跑（2）", "走(未知)", "for {}", "for range 9 { for range 9 { for range 9 { fmt.Println(1) } } }", "走(1)\n走("} {
		if play(outings[0], src).problem == "" {
			t.Error(src)
		}
	}
	if r := play(outings[2], "走(1)\n走(2)"); r.line != 2 || r.steps[1].kind != "splash" {
		t.Fatal(r)
	}
}
func TestPlayWindow(t *testing.T) {
	dir := t.TempDir()
	g := openGame(dir)
	tt := ui.NewTester(g.view, 1280, 740)
	click := func(s string) {
		t.Helper()
		if e := tt.Click(s); e != nil {
			t.Fatal(e)
		}
		tt.Frame()
	}
	click("▶    运行")
	if !g.trail.playing {
		t.Fatal("未开始")
	}
	g.trail.start = time.Now().Add(-2 * time.Second)
	tt.Frame()
	if g.trail.won || g.trail.feedback == "" {
		t.Fatal(g.trail)
	}
	click("走一步")
	click("▶    运行")
	g.trail.start = time.Now().Add(-2 * time.Second)
	tt.Frame()
	if !g.trail.won {
		t.Fatal(g.trail)
	}
	click("下一关   →")
	if saved := openGame(dir); !saved.Cleared[0] || saved.Stop != 1 {
		t.Fatal(saved.Stop)
	}
	click("课程目录")
	click("03     扑通！")
	if g.Stop != 2 {
		t.Fatal(g.Stop)
	}
	click("清空")
	r, ok := tt.Find("点路面写指令")
	if !ok {
		t.Fatal("场景未找到")
	}
	pt := ground(r, 4).at(1, 0, 0)
	tt.ClickAt(pt.x, pt.y)
	tt.Frame()
	if g.trail.code != "走(1)" {
		t.Fatal("路面没有写入", g.trail.code)
	}
	click("跳一下")
	click("▶    运行")
	g.trail.start = time.Now().Add(-2 * time.Second)
	tt.Frame()
	if !g.trail.won {
		t.Fatal(g.trail)
	}
}
func TestMeadowShots(t *testing.T) {
	if os.Getenv("SHOT") == "" {
		t.Skip()
	}
	for _, s := range []struct {
		name    string
		i, w, h int
	}{{"berry", 0, 1320, 810}, {"water", 2, 990, 628}, {"river", 10, 1070, 650}, {"finish", 11, 1250, 740}} {
		g := openGame("")
		g.enter(s.i)
		if s.i == 2 || s.i == 11 {
			if s.i == 11 {
				g.trail.edit(outings[s.i].solution)
			}
			g.trail.begin(s.i)
			g.trail.start = time.Now().Add(-20 * time.Second)
		}
		tt := ui.NewTester(g.view, s.w, s.h)
		tt.Frame()
		f, err := os.Create("dist/" + s.name + ".png")
		if err != nil {
			t.Fatal(err)
		}
		if err = png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
}

func TestNewClassroom(t *testing.T) {
	g := openGame("")
	for i, l := range cards {
		g.lessonAt(i)
		g.tryBody()
		if !g.class.ran || g.class.passed {
			t.Fatal(l.Title, "预置错误分支")
		}
		g.class.body = l.Lines(l.Options[0])
		g.tryBody()
		if !g.class.passed {
			t.Fatal(l.Title, "正确写法未通过")
		}
	}
	g.lessonAt(0)
	g.class.body = "fmt.Println(9+8)"
	g.tryBody()
	if g.class.worker != nil || !g.class.confirm {
		t.Fatal("需要明确选择后才可调用本地编译器")
	}
}
func TestTeachingScreens(t *testing.T) {
	if os.Getenv("SHOT") == "" {
		t.Skip()
	}
	for _, name := range []string{"trace", "class", "jump"} {
		g := openGame("")
		g.enter(10)
		g.trail.edit("for range 4 {\n  if 前面有水() {\n    跳()\n  } else {\n    走(1)\n  }\n}")
		g.trail.begin(10)
		g.trail.start = time.Now().Add(-beat*3 - 130*time.Millisecond)
		if name == "class" {
			g.lessonAt(0)
		}
		if name == "jump" {
			g.enter(2)
			g.trail.edit("走(1)\n跳()")
			g.trail.begin(2)
			g.trail.start = time.Now().Add(-beat - 165*time.Millisecond)
		}
		tt := ui.NewTester(g.view, 1140, 705)
		tt.Frame()
		f, e := os.Create("dist/" + name + ".png")
		if e != nil {
			t.Fatal(e)
		}
		if e = png.Encode(f, tt.Image()); e != nil {
			t.Fatal(e)
		}
		f.Close()
	}
}
