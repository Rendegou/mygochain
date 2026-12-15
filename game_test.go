package main

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"strings"
	"testing"
	"time"
)

func TestCourse(t *testing.T) {
	g := openGame("")
	g.Classic = true
	g.legacy = true
	for i, l := range cards {
		t.Run(l.Title, func(t *testing.T) {
			g.load(i)
			for _, slot := range []string{"SLOT", "PLACE_HERE"} {
				if s := l.Lines(slot); strings.Count(s, slot) != 1 {
					t.Fatalf("插槽丢失 %s", s)
				}
			}
			for j := 2; j >= 0; j-- {
				s := l.Source(l.Options[j])
				if !strings.Contains(s, "func main()") {
					t.Fatal(s)
				}
				g.pick = j
				g.attempt()
				if g.passed != (j == 0) {
					t.Fatalf("%s %v", l.Title, j)
				}
			}
			if testing.Verbose() {
				t.Log(i+1, l.Title, runs[i][0](), runs[i][1](), runs[i][2]())
			}
			g.load(i)
			g.mode = 1
			g.input = l.Options[0]
			g.attempt()
			if !g.passed {
				t.Fatal("输入正确却未通过")
			}
		})
	}
	if len(g.Done) != len(cards) {
		t.Fatal("进度丢失")
	}
}
func TestJourney(t *testing.T) {
	dir := t.TempDir()
	g := openGame(dir)
	g.navigate(4)
	g.pick = 1
	g.attempt()
	g = openGame(dir)
	if g.at != 4 || !g.Review[cards[4].Title] {
		t.Fatal("错题未保存")
	}
	g.expedition()
	for range 3 {
		g.input = cards[4].Options[1]
		g.attempt()
	}
	if g.page != 4 {
		t.Fatal("生命结算错误")
	}
	g.expedition()
	g.input = cards[4].Options[0]
	g.attempt()
	g.next()
	if g.page != 3 || openGame(dir).Stars != 1 {
		t.Fatal("远征奖励未保存")
	}
}
func TestLabs(t *testing.T) {
	x := [4]hash{digestOf("a"), digestOf("b"), digestOf("c"), digestOf("d")}
	for i := range x {
		if proof(x, i, x[i]) != root(x) || proof(x, i, hash{}) == root(x) {
			t.Fatal("证明错误")
		}
	}
	var l Lab
	l.reset()
	l.fake = true
	l.transfer()
	if l.spent {
		t.Fatal("篡改后仍能支付")
	}
	l.fake = false
	l.transfer()
	if !l.spent {
		t.Fatal("正常支付被拒绝")
	}
	l.transfer()
	if !strings.Contains(l.msg, "重复") {
		t.Fatal(l.msg)
	}
	l.mine(500)
	if !l.found || digestOf(fmt.Sprintf("Go:%d", l.nonce))[0] >= 16 {
		t.Fatal(l.nonce)
	}
}
func TestUI(t *testing.T) {
	g := openGame("")
	g.Classic = true
	g.legacy = true
	tt := ui.NewTester(g.view, 1280, 780)
	click := func(s string) {
		t.Helper()
		if err := tt.Click(s); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	click(`"晚安"`)
	click("▶    运行代码")
	if g.passed || g.result != "晚安" {
		t.Fatal(g.pick, g.result)
	}
	click(`"你好"`)
	click("▶    运行代码")
	if !g.passed {
		t.Fatal(g.result)
	}
	click("下一关    →")
	if g.at != 1 {
		t.Fatal(g.at)
	}
	click("自己填")
	if g.mode != 1 {
		t.Fatal("切换失败")
	}
	click("自由写")
	if g.mode != 2 {
		t.Fatal("编辑器没打开")
	}
	click("◇    体素实验室")
	click("切换首字母")
	if g.lab.text != "go" {
		t.Fatal("实验没有更新")
	}
}
func TestLocal(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	start := time.Now()
	if s := runLocal(cards[1].Source("2 + 1")); s != "3\n" {
		t.Fatalf("%q (%v)", s, time.Since(start))
	}
}

func TestWorkshop(t *testing.T) {
	var w Workshop
	w.open(0)
	if len(w.cards) < len(starts)-1 || len(guides) != len(starts)-1 {
		t.Fatal("某章缺少示范或拼装")
	}
	for i := range w.cards {
		w.open(i)
		w.choose(1)
		if len(w.chosen) != 0 {
			t.Fatalf("第 %d 关乱序通过", i)
		}
		for j := range w.cards[i].Pieces {
			w.choose(j)
			w.choose(j)
		}
		if len(w.chosen) != len(w.cards[i].Pieces) {
			t.Fatal(i)
		}
	}
	if _, err := parsePack([]byte("[{}]")); err == nil {
		t.Fatal("缺少字段的课程包未被拒绝")
	}
}
func TestGuideAndPuzzleUI(t *testing.T) {
	g := openGame("")
	g.Classic = true
	g.legacy = true
	tt := ui.NewTester(g.view, 1120, 690)
	for _, s := range []string{"本章示范", "下一步   →", "下一步   →", "我来试试", "拼装工坊", "fmt", ".", "Println", "(", `"我会了"`, ")"} {
		if e := tt.Click(s); e != nil {
			t.Fatal(s, e)
		}
		tt.Frame()
	}
	if len(g.work.chosen) != 6 {
		t.Fatal(g.work.chosen)
	}
}
