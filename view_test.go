package main

import (
	"github.com/egoist/mygo/ui"
	"image/png"
	"os"
	"testing"
)

func TestScreens(t *testing.T) {
	if os.Getenv("SHOT") == "" {
		t.Skip()
	}
	g := openGame("")
	g.Classic = true
	g.legacy = true
	for _, spec := range []struct {
		name    string
		w, h, i int
	}{{"start", 1320, 820, 0}, {"work", 1100, 700, 0}, {"guide", 1100, 700, 0}, {"small", 990, 630, 76}, {"lab", 1200, 780, 0}, {"night", 1140, 700, 62}} {
		g.load(spec.i)
		if spec.name == "work" {
			g.page = 5
			g.work.open(0)
		}
		if spec.name == "guide" {
			g.guide = 2
		}
		if spec.name == "lab" {
			g.page = 2
			g.lab.reset()
			g.lab.text = "go"
		}
		if spec.name == "night" {
			g.Palette = 3
			g.pick = 0
			g.attempt()
		}
		tt := ui.NewTester(g.view, spec.w, spec.h)
		tt.Frame()
		f, e := os.Create("dist/" + spec.name + ".png")
		if e != nil {
			t.Fatal(e)
		}
		if e = png.Encode(f, tt.Image()); e != nil {
			t.Fatal(e)
		}
		f.Close()
	}
}
