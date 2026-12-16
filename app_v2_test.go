package main

import (
	"arcchain/internal/roguelike"
	"image/png"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestAppV2EndToEnd(t *testing.T) {
	dir := t.TempDir()
	app := openAppV2(dir)
	tt := ui.NewTester(app.view, 1300, 800)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("click %q failed: %v", label, err)
		}
		tt.Frame()
	}

	// 1. Level 1 fails with starter, then passes after applying reference via 3-stage hint.
	click("▶  运行并观察")
	if app.passed {
		t.Fatal("starter should not pass level 1")
	}
	click("提示 1/3")
	click("再提示")
	click("看参考")
	click("填入示范")
	click("单步")
	if !app.passed || !app.save.Cleared["c1-01"] {
		t.Fatalf("expected level 1 cleared, got passed=%v feedback=%q", app.passed, app.feedback)
	}

	// 2. Verify persistence across restart.
	reloaded := openAppV2(dir)
	if !reloaded.save.Cleared["c1-01"] || reloaded.save.Crystals < 20 {
		t.Fatalf("progress not persisted: %#v", reloaded.save)
	}

	// 3. Navigate to Directory and jump to level 18 (hash tamper) & test interactive toy.
	click("课程目录")
	click("18 揪出历史篡改者")
	if app.level().Number != 18 {
		t.Fatalf("expected level 18, got %d", app.level().Number)
	}
	click("模拟黑客改第 2 块")
	if app.toyIdx != 1 {
		t.Fatalf("expected toyIdx 1, got %d", app.toyIdx)
	}

	// 4. Switch to Roguelike Node Defense and clear wave 1 + pick relic.
	click("节点守卫战")
	if app.rogue == nil {
		t.Fatal("roguelike run not initialized")
	}
	app.rogue.Code = app.rogue.CurrentWave().Solution
	app.rogueVersion++
	tt.Frame()
	click("⚡  部署 Go 防线（验证全部样本）")
	if !app.rogue.Choosing || len(app.rogue.Offer) != 3 {
		t.Fatalf("expected relic offer after clearing wave 1, got choosing=%v feedback=%q", app.rogue.Choosing, app.rogue.Feedback)
	}
	click(app.rogue.Offer[0].Name)
	if app.rogue.WaveIdx != 1 {
		t.Fatalf("expected wave 2 after picking relic, got idx=%d", app.rogue.WaveIdx)
	}
}

func TestAppV2Shots(t *testing.T) {
	if os.Getenv("SHOT") == "" {
		t.Skip()
	}
	shot := func(name string, w, h int, setup func(a *AppV2)) {
		a := openAppV2("")
		setup(a)
		tt := ui.NewTester(a.view, w, h)
		tt.Frame()
		f, err := os.Create("dist/" + name + ".png")
		if err != nil {
			t.Fatal(err)
		}
		if err = png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}

	shot("v2_crates", 1300, 800, func(a *AppV2) {
		a.enterLevel(3) // 04 账目加减更新
		a.code = a.level().Solution
		a.runLevel(true)
		a.stepIdx = len(a.res.Frames) - 1
	})
	shot("v2_conveyor", 1280, 780, func(a *AppV2) {
		a.enterLevel(9) // 10 流水线过滤坏包裹
		a.code = a.level().Solution
		a.runLevel(true)
		a.stepIdx = len(a.res.Frames) - 1
	})
	shot("v2_chain_toy", 1280, 780, func(a *AppV2) {
		a.enterLevel(17) // 18 揪出历史篡改者
		a.toyIdx = 1
	})
	shot("v2_merkle", 1280, 780, func(a *AppV2) {
		a.enterLevel(18) // 19 点亮默克尔树根
		a.code = a.level().Solution
		a.runLevel(true)
		a.stepIdx = len(a.res.Frames) - 1
	})
	shot("v2_vault", 1280, 780, func(a *AppV2) {
		a.enterLevel(19) // 20 整袋花钱与找零
		a.code = a.level().Solution
		a.runLevel(true)
		a.stepIdx = len(a.res.Frames) - 1
	})
	shot("v2_mining", 1280, 780, func(a *AppV2) {
		a.enterLevel(24) // 25 启动工作量矿机
		a.code = a.level().Solution
		a.runLevel(true)
		a.stepIdx = len(a.res.Frames) - 1
	})
	shot("v2_rogue_wave", 1280, 780, func(a *AppV2) {
		a.mode = ModeRogue
		a.rogue = roguelike.NewRun()
	})
	shot("v2_rogue_relic", 1280, 780, func(a *AppV2) {
		a.mode = ModeRogue
		a.rogue = roguelike.NewRun()
		a.rogue.Submit(a.rogue.CurrentWave().Solution)
	})
	shot("v2_directory", 1280, 780, func(a *AppV2) {
		a.save.Cleared["c1-01"] = true
		a.save.Cleared["c1-02"] = true
		a.save.Cleared["c1-03"] = true
		a.save.Cleared["c1-04"] = true
		a.save.Cleared["c1-05"] = true
		a.save.Crystals = 100
		a.mode = ModeDirectory
	})
}
