//go:generate go run ./cmd/bake
package main

import (
	"arcchain/internal/lesson"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"go/format"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"time"
)

//go:embed courses/go.arc
var course string
var cards []lesson.Card
var starts []int

func init() {
	var err error
	cards, err = lesson.Parse(course)
	if err != nil {
		panic(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256([]byte(strings.ReplaceAll(course, "\r", "")))) != digest || len(cards) != len(runs) {
		panic("课程有改动，请运行 go generate")
	}
	for i, l := range cards {
		if i == 0 || cards[i-1].Island != l.Island {
			starts = append(starts, i)
		}
	}
	starts = append(starts, len(cards))
}
func output(v ...any) string { return strings.TrimSuffix(fmt.Sprintln(v...), "\n") }

type Progress struct {
	Fast               int
	Adventures         map[string]string
	Stop               int
	Classic            bool
	Cleared            [12]bool
	At, Palette, Stars int
	Done, Review       map[string]bool
	Drafts             map[string]string
}
type Game struct {
	legacy         bool
	class          classroom
	trail          trail
	menu           bool
	guide          int
	reveal         bool
	programAt      int
	work           Workshop
	snippet        string
	earned, missed bool
	Progress
	home, warning                  string
	at, pick, mode                 int
	order                          []int
	hint, passed, list             bool
	message, result, input, editor string
	program                        chan string
	journey                        []int
	lives                          int
	win                            time.Time
	lab                            Lab
	page                           int
}

func openGame(home string) *Game {
	g := &Game{home: home}
	if home != "" {
		b, err := os.ReadFile(filepath.Join(home, "progress.json"))
		if err == nil {
			err = json.Unmarshal(b, &g.Progress)
		}
		if err != nil && !os.IsNotExist(err) {
			g.warning = "读档失败，已暂停写入"
			g.home = ""
		}
	}
	if g.Fast < 0 || g.Fast > 2 {
		g.Fast = 0
	}
	if g.Adventures == nil {
		g.Adventures = map[string]string{}
	}
	if g.Done == nil {
		g.Done = map[string]bool{}
	}
	if g.Review == nil {
		g.Review = map[string]bool{}
	}
	if g.Drafts == nil {
		g.Drafts = map[string]string{}
	}
	if g.At < 0 || g.At >= len(cards) {
		g.At = 0
	}
	if g.Palette < 0 || g.Palette >= len(themes) {
		g.Palette = 0
	}
	g.load(g.At)
	if g.Stop < 0 || g.Stop >= len(outings) {
		g.Stop = 0
	}
	if !g.Classic {
		g.startIsland(g.Stop)
	}
	return g
}
func (g *Game) save() {
	if g.home == "" {
		return
	}
	path := filepath.Join(g.home, "progress.json")
	data, _ := json.MarshalIndent(g.Progress, "", "  ")
	err := os.MkdirAll(g.home, 0700)
	if err == nil {
		err = os.WriteFile(path+".tmp", data, 0600)
	}
	if err == nil {
		err = os.Rename(path+".tmp", path)
	}
	if err != nil {
		g.warning = "存档失败，请检查目录权限"
	} else {
		g.warning = ""
	}
}
func (g *Game) load(i int) {
	g.at = i
	g.startMission(i)
	g.reveal = true
	g.guide = 0
	g.snippet = cards[i].Lines("SLOT")
	g.earned = false
	g.missed = false
	g.pick = -1
	g.passed = false
	g.hint = false
	g.list = false
	g.mode = 0
	g.page = 0
	g.message = ""
	g.result = ""
	g.input = ""
	g.editor = ""
	g.win = time.Time{}
	g.order = rand.Perm(3)
	if g.journey == nil {
		g.At = i
	}
}
func (g *Game) chapter() int {
	for i, n := range starts {
		if n > g.at {
			return i - 1
		}
	}
	return 0
}
func (g *Game) navigate(i int) { g.journey = nil; g.load(i); g.save() }
func (g *Game) expedition() {
	var due, other []int
	for i, c := range cards {
		if g.Review[c.Title] {
			due = append(due, i)
		} else if g.Done[c.Title] {
			other = append(other, i)
		}
	}
	for _, v := range [][]int{due, other} {
		rand.Shuffle(len(v), func(i, j int) { v[i], v[j] = v[j], v[i] })
	}
	pool := append(due, other...)
	if len(pool) == 0 {
		return
	}
	g.journey = pool[:min(5, len(pool))]
	g.lives = 3
	g.load(g.journey[0])
	g.mode = 1
}
func (g *Game) next() {
	if g.journey != nil {
		if len(g.journey) == 1 {
			g.Stars++
			g.save()
			g.page = 3
			return
		}
		g.journey = g.journey[1:]
		g.load(g.journey[0])
		g.mode = 1
		return
	}
	if g.at+1 < len(cards) {
		g.navigate(g.at + 1)
	} else {
		g.page = 3
	}
}
func normalized(s string) string {
	out, err := format.Source([]byte("package main\nfunc main(){\n" + strings.TrimSpace(s) + "\n}"))
	if err != nil {
		return strings.TrimSpace(s)
	}
	return string(out)
}
func (g *Game) attempt() {
	g.guide = 0
	g.list = false
	if g.passed {
		return
	}
	l := cards[g.at]
	if g.mode == 1 {
		g.pick = -1
		for j, opt := range l.Options {
			if normalized(strings.Replace(l.Body, "@", g.input, 1)) == normalized(strings.Replace(l.Body, "@", opt, 1)) {
				g.pick = j
				break
			}
		}
	}
	g.result = ""
	if g.pick < 0 {
		if g.mode == 1 {
			g.message = "还没拼出本关的写法。试试提示，或切到自由写运行别的解法。"
		} else {
			g.message = "先点一块代码，放进蓝色空位。"
		}
		return
	}
	g.result = runs[g.at][g.pick]()
	if g.result == "" {
		g.result = "（空行）"
	}
	if g.pick != 0 {
		g.message = l.Hint
		g.Review[l.Title] = true
		g.missed = true
		if g.journey != nil {
			g.lives--
			if g.lives == 0 {
				g.page = 4
			}
		}
	} else {
		g.win = time.Now()
		g.passed = true
		g.earned = !g.Done[l.Title]
		g.Done[l.Title] = true
		g.message = l.Why
		if !g.hint && !g.missed {
			delete(g.Review, l.Title)
		}
	}
	g.save()
}
func main() {
	home, e := os.UserConfigDir()
	if e != nil {
		log.Fatal(e)
	}
	app := openAppV2(filepath.Join(home, "ArcChain"))
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "ArcChain    ·    Go 与区块链体素工坊", Width: 1320, Height: 840, MinWidth: 1000, MinHeight: 660, Content: ui.View(app.view)})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
