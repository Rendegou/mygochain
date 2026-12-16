package main

import (
	"arcchain/internal/bench"
	"image/png"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestStructAlignmentInteractivePuzzle(t *testing.T) {
	sw := NewSimWorld()
	sw.Credits = 500
	if !sw.BuildTurret(1, TurretCache) {
		t.Fatal("failed to build L1 cache turret")
	}
	_, sz0, pad0 := ComputeStructLayout(sw.Slots[1].StructOrder)
	if sz0 != 40 || pad0 != 21 {
		t.Fatalf("expected unaligned 40B (21B pad), got %dB (%dB pad)", sz0, pad0)
	}
	// Move HP (idx 1) to pos 0, and Armor (idx 3) to pos 1 -> [HP(8), Armor(8), Active(1), Shield(1), Tag(1)] = 24B!
	sw.SwapStructField(1, 1, 0) // [HP, Active, Shield, Armor, Tag]
	sw.SwapStructField(1, 3, 2) // [HP, Active, Armor, Shield, Tag]
	sw.SwapStructField(1, 2, 1) // [HP, Armor, Active, Shield, Tag]
	_, sz1, pad1 := ComputeStructLayout(sw.Slots[1].StructOrder)
	if sz1 != 24 || pad1 != 5 || !sw.Slots[1].StructAligned24B() {
		t.Fatalf("expected optimal 24B (5B pad), got %dB (%dB pad)", sz1, pad1)
	}
}

func TestRealTimeCombatAndGCFreeze(t *testing.T) {
	sw := NewSimWorld()
	sw.Credits = 600
	sw.BuildTurret(1, TurretPool)
	sw.BuyTune1(1) // Enable sync.Pool zero-alloc!
	sw.BuildTurret(2, TurretBloom)
	sw.BuyTune1(2)

	// Force GC STW and verify Manual GC clears it immediately.
	sw.HeapUsage = 100
	sw.Tick(0.05)
	if sw.GCFreezeTimer <= 0 {
		t.Fatal("expected GC STW freeze when heap hits 100%")
	}
	sw.TriggerManualGC()
	if sw.GCFreezeTimer != 0 || sw.HeapUsage >= 60 {
		t.Fatalf("manual GC did not break freeze: timer=%v heap=%v", sw.GCFreezeTimer, sw.HeapUsage)
	}

	// Launch Wave 1 and simulate combat frames until wave clears!
	sw.StartWave()
	for step := 0; step < 600 && sw.WaveActive; step++ {
		sw.Tick(0.05)
	}
	if sw.WaveActive || sw.WaveNum != 2 || sw.TotalKills < 8 {
		t.Fatalf("wave 1 did not resolve cleanly: active=%v wave=%d kills=%d hp=%.0f",
			sw.WaveActive, sw.WaveNum, sw.TotalKills, sw.CoreHP)
	}
}

func TestGopherCoreUI(t *testing.T) {
	dir := t.TempDir()
	app := openGopherCoreApp(dir)
	app.staticTime = 1.5
	tt := ui.NewTester(app.view, 1380, 840)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("click %q failed: %v", label, err)
		}
		tt.Frame()
	}

	// Select empty slot S2 and build a sync.Pool turret!
	click("S2")
	click("90")
	if app.sim.Slots[1].Kind != TurretPool {
		t.Fatalf("expected TurretPool on slot 2, got %v", app.sim.Slots[1].Kind)
	}
	// Trigger active abilities
	click("并发 GC")
	click("L1 超频")
	click("熔断护盾")
	if app.sim.L1BoostActive <= 0 || app.sim.ShieldActive <= 0 {
		t.Fatal("active abilities did not trigger")
	}

	// Open Go Kernel Overclock Drawer and verify real Go GOLD flash!
	click("进入 Go 内核编辑器")
	if !app.kernelOpen {
		t.Fatal("kernel drawer did not open")
	}
	w := kernelWaveFor(TurretPool, app.waves)
	rep := app.engine.Evaluate(w.Reference, w.Harness, w.SLA)
	if !rep.Passed || rep.Tier != bench.TierGold {
		t.Fatalf("pool kernel reference did not achieve GOLD: %+v", rep)
	}
	// Persist & reload verification
	app.save.KernelGold["t2"] = true
	app.save.KernelBestNs["t2"] = rep.NsPerOp
	app.persist()
	reloaded := openGopherCoreApp(dir)
	if !reloaded.sim.KernelGold[TurretPool] {
		t.Fatal("GOLD kernel unlock did not persist across restart")
	}
}

func TestGopherCoreShots(t *testing.T) {
	if os.Getenv("SHOT") == "" {
		t.Skip()
	}
	shot := func(name string, w, h int, setup func(a *GopherCoreApp)) {
		a := openGopherCoreApp("")
		a.staticTime = 2.6
		setup(a)
		tt := ui.NewTester(a.view, w, h)
		tt.Frame()
		// Second frame populates screen positions so laser beams & popups align cleanly!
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

	// 1. Live multi-turret real-time battle with Build Dock!
	shot("core_battle_live", 1380, 840, func(a *GopherCoreApp) {
		a.sim.Credits = 340
		a.sim.WaveNum = 4
		a.sim.BuildTurret(1, TurretPool)
		a.sim.BuyTune1(1)
		a.sim.BuildTurret(2, TurretBloom)
		a.sim.BuyTune1(2)
		a.sim.BuildTurret(4, TurretShards)
		a.sim.BuyTune1(4)
		a.sim.BuildTurret(6, TurretCache)
		a.sim.SelectedSlot = 3 // empty slot -> shows Kubai Middleware Build Dock!
		a.sim.StartWave()
		// Populate screen positions via 1st tick + synthetic combat frame
		a.sim.spawnEnemy(EnemyDDoS)
		a.sim.spawnEnemy(EnemyGhost)
		a.sim.spawnEnemy(EnemyBomber)
		a.sim.spawnEnemy(EnemyDisruptor)
		a.sim.spawnEnemy(EnemyJuggernaut)
		for i, e := range a.sim.Enemies {
			e.Dist = 7.4 + float64(i)*0.75
			e.Angle = -0.85 + float64(i)*0.45
		}
		a.sim.Enemies[1].Priority = true
		a.sim.L1HitRate = 88
		a.sim.HeapUsage = 34
		a.sim.LockContention = 14
		// Pre-layout pass to seed exact screen coords for beams
		tmp := ui.NewTester(a.view, 1380, 840)
		tmp.Frame()
		a.sim.Beams = append(a.sim.Beams,
			BeamFX{From: a.sim.SlotScreenPos[0], To: a.sim.Enemies[0].ScreenPos, Color: colCyan, TTL: 0.14, Max: 0.16, Overdrive: false},
			BeamFX{From: a.sim.SlotScreenPos[2], To: a.sim.Enemies[1].ScreenPos, Color: colViolet, TTL: 0.15, Max: 0.16, Overdrive: true},
			BeamFX{From: a.sim.SlotScreenPos[1], To: a.sim.Enemies[2].ScreenPos, Color: colEmerald, TTL: 0.15, Max: 0.16, Overdrive: true},
			BeamFX{From: a.sim.GopherPt, To: a.sim.Enemies[1].ScreenPos, Color: colCyan, TTL: 0.18, Max: 0.22, Overdrive: true},
		)
		a.sim.Popups = append(a.sim.Popups,
			FloatText{Pos: pt2{a.sim.Enemies[1].ScreenPos.x, a.sim.Enemies[1].ScreenPos.y - 26}, Text: "CRIT -92", Color: colViolet, TTL: 0.6, Max: 0.72},
		)
	})

	// 2. Live Interactive Struct Alignment Tuner (40B red padding holes + 8-core MESI bar)!
	shot("core_struct_tuner", 1380, 840, func(a *GopherCoreApp) {
		a.sim.Credits = 280
		a.sim.WaveNum = 4
		a.sim.BuildTurret(2, TurretCache)
		a.sim.BuildTurret(5, TurretPool)
		a.sim.SelectedSlot = 2 // L1 Cache Turret selected -> shows interactive 40B->24B click reorderer!
		a.sim.spawnEnemy(EnemyDisruptor)
		a.sim.spawnEnemy(EnemyDDoS)
		a.sim.Enemies[0].Dist = 8.4
		a.sim.Enemies[0].Angle = -0.3
		a.sim.Enemies[1].Dist = 9.2
		a.sim.Enemies[1].Angle = 0.5
		a.sim.Slots[2].Jammed = true
		a.sim.L1HitRate = 42
	})

	// 3. Dramatic GC STW FREEZE mid-battle!
	shot("core_gc_freeze", 1380, 840, func(a *GopherCoreApp) {
		a.sim.Credits = 190
		a.sim.WaveNum = 2
		a.sim.BuildTurret(2, TurretPool)
		a.sim.SelectedSlot = 2
		a.sim.HeapUsage = 100
		a.sim.GCFreezeTimer = 1.4
		a.sim.CoreHP = 64
		a.sim.spawnEnemy(EnemyBomber)
		a.sim.spawnEnemy(EnemyBomber)
		a.sim.spawnEnemy(EnemyDDoS)
		a.sim.Enemies[0].Dist = 6.9
		a.sim.Enemies[0].Angle = -0.45
		a.sim.Enemies[1].Dist = 7.8
		a.sim.Enemies[1].Angle = 0.35
		a.sim.Enemies[2].Dist = 8.4
		a.sim.Enemies[2].Angle = -1.2
	})

	// 4. Wave 10 FINAL BOSS + Real Go Kernel Overclock Drawer with GOLD OVERDRIVE!
	shot("core_boss_kernel", 1380, 840, func(a *GopherCoreApp) {
		a.sim.WaveNum = 10
		a.sim.Credits = 640
		a.sim.BuildTurret(1, TurretPool)
		a.sim.BuyTune1(1)
		a.sim.BuildTurret(3, TurretShards)
		a.sim.BuyTune1(3)
		a.sim.BuildTurret(5, TurretPrism)
		a.sim.BuyTune1(5)
		a.sim.KernelGold[TurretPrism] = true
		a.sim.KernelGold[TurretPool] = true
		a.sim.KernelGold[TurretShards] = true
		a.sim.KernelBestNs[TurretPrism] = 0.8
		a.sim.ShieldActive = 3.2
		a.sim.L1HitRate = 99
		a.sim.LockContention = 4
		a.sim.spawnEnemy(EnemyBoss)
		a.sim.spawnEnemy(EnemyJuggernaut)
		a.sim.Enemies[0].Dist = 8.8
		a.sim.Enemies[0].Angle = -0.35
		a.sim.Enemies[1].Dist = 8.2
		a.sim.Enemies[1].Angle = 0.45
		a.openKernelDrawer(TurretPrism)
		w := kernelWaveFor(TurretPrism, a.waves)
		a.kernelCode = w.Reference
		rep := a.engine.Evaluate(w.Reference, w.Harness, w.SLA)
		a.lastReport = &rep
		tmp := ui.NewTester(a.view, 1380, 840)
		tmp.Frame()
		a.sim.Beams = append(a.sim.Beams,
			BeamFX{From: a.sim.SlotScreenPos[5], To: a.sim.Enemies[0].ScreenPos, Color: colAmber, TTL: 0.16, Max: 0.16, Overdrive: true},
			BeamFX{From: a.sim.SlotScreenPos[3], To: a.sim.Enemies[0].ScreenPos, Color: ui.Hex("#f472b6"), TTL: 0.16, Max: 0.16, Overdrive: true},
		)
	})
}
