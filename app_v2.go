package main

import (
	"arcchain/internal/curriculum"
	"arcchain/internal/govm"
	"arcchain/internal/roguelike"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

type AppMode int

const (
	ModeLearn AppMode = iota
	ModeRogue
	ModeDirectory
)

type SaveV2 struct {
	LevelIdx int               `json:"level_idx"`
	Cleared  map[string]bool   `json:"cleared"`
	Drafts   map[string]string `json:"drafts"`
	Crystals int               `json:"crystals"`
	BestWave int               `json:"best_wave"`
	SpeedIdx int               `json:"speed_idx"`
}

type AppV2 struct {
	home    string
	warning string
	save    SaveV2

	levels   []curriculum.Level
	mode     AppMode
	code     string
	version  int
	hintStep int // 0=concept, 1=hint1, 2=hint2, 3=solution preview
	toyIdx   int // -1 = none
	hoverTip string

	// Live execution & step-by-step debugger state
	res      govm.Result
	hasRun   bool
	passed   bool
	feedback string
	playing  bool
	stepIdx  int
	stepAt   time.Time

	// Roguelike Node Defense state
	rogue        *roguelike.RunState
	rogueVersion int
	rogueHint    bool
}

func openAppV2(home string) *AppV2 {
	a := &AppV2{
		home:   home,
		levels: curriculum.AllLevels(),
		toyIdx: -1,
		save: SaveV2{
			Cleared: map[string]bool{},
			Drafts:  map[string]string{},
		},
	}
	// Auto-load optional JSON course packs next to executable for extensibility.
	if exe, err := os.Executable(); err == nil {
		packs := curriculum.LoadCustomPacks(filepath.Join(filepath.Dir(exe), "packs"), len(a.levels)+1)
		a.levels = append(a.levels, packs...)
	}
	if home != "" {
		if b, err := os.ReadFile(filepath.Join(home, "progress_v2.json")); err == nil {
			_ = json.Unmarshal(b, &a.save)
		}
	}
	if a.save.Cleared == nil {
		a.save.Cleared = map[string]bool{}
	}
	if a.save.Drafts == nil {
		a.save.Drafts = map[string]string{}
	}
	if a.save.LevelIdx < 0 || a.save.LevelIdx >= len(a.levels) {
		a.save.LevelIdx = 0
	}
	if a.save.SpeedIdx < 0 || a.save.SpeedIdx > 2 {
		a.save.SpeedIdx = 0
	}
	a.enterLevel(a.save.LevelIdx)
	return a
}

func (a *AppV2) persist() {
	if a.home == "" {
		return
	}
	path := filepath.Join(a.home, "progress_v2.json")
	data, _ := json.MarshalIndent(a.save, "", "  ")
	if err := os.MkdirAll(a.home, 0700); err != nil {
		a.warning = "存档目录不可写"
		return
	}
	if err := os.WriteFile(path+".tmp", data, 0600); err != nil {
		a.warning = "存档写入失败"
		return
	}
	if err := os.Rename(path+".tmp", path); err != nil {
		a.warning = "存档更新失败"
		return
	}
	a.warning = ""
}

func (a *AppV2) level() curriculum.Level {
	return a.levels[a.save.LevelIdx]
}

func (a *AppV2) enterLevel(idx int) {
	if idx < 0 || idx >= len(a.levels) {
		return
	}
	a.saveCurrentDraft()
	a.save.LevelIdx = idx
	lvl := a.levels[idx]
	if draft, ok := a.save.Drafts[lvl.ID]; ok && strings.TrimSpace(draft) != "" {
		a.code = draft
	} else {
		a.code = lvl.Starter
	}
	a.version++
	a.hintStep = 0
	a.toyIdx = -1
	a.hasRun = false
	a.passed = false
	a.playing = false
	a.feedback = ""
	a.res = govm.Result{}
	a.stepIdx = 0
	a.mode = ModeLearn
	a.persist()
}

func (a *AppV2) saveCurrentDraft() {
	if len(a.levels) == 0 || a.save.LevelIdx < 0 || a.save.LevelIdx >= len(a.levels) {
		return
	}
	id := a.levels[a.save.LevelIdx].ID
	if a.code != "" && len(a.code) < 16384 {
		a.save.Drafts[id] = a.code
	}
}

func (a *AppV2) stepDelay() time.Duration {
	return []time.Duration{480 * time.Millisecond, 240 * time.Millisecond, 110 * time.Millisecond}[a.save.SpeedIdx]
}

func (a *AppV2) runLevel(singleStep bool) {
	lvl := a.level()
	a.saveCurrentDraft()
	res, ok, msg := lvl.Eval(a.code)
	a.res = res
	a.hasRun = true
	a.passed = ok
	a.feedback = msg
	a.toyIdx = -1
	if ok {
		if !a.save.Cleared[lvl.ID] {
			a.save.Cleared[lvl.ID] = true
			a.save.Crystals += 20
		}
		a.persist()
	}
	if len(res.Frames) == 0 {
		a.playing = false
		a.stepIdx = 0
		return
	}
	if singleStep || (len(res.Frames) <= 1 && !ok) {
		a.playing = false
		a.stepIdx = 0
	} else {
		a.playing = true
		a.stepIdx = 0
		a.stepAt = time.Now()
	}
}

func (a *AppV2) tick(c *ui.Context) {
	if !a.playing {
		return
	}
	if len(a.res.Frames) == 0 {
		a.playing = false
		return
	}
	delay := a.stepDelay()
	if time.Since(a.stepAt) >= delay {
		if a.stepIdx+1 < len(a.res.Frames) {
			a.stepIdx++
			a.stepAt = time.Now()
		} else {
			a.playing = false
		}
		c.Invalidate()
	}
	if a.playing {
		c.After(30 * time.Millisecond)
	}
}

func (a *AppV2) insertChip(target *string, version *int, snippet string) {
	src := *target
	// If code ends with an empty indented line after a comment, insert neatly on that line.
	lines := strings.Split(src, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.TrimSpace(lines[i]) == "" {
			lines[i] = lines[i] + snippet
			*target = strings.Join(lines, "\n")
			*version++
			return
		}
	}
	if strings.TrimSpace(src) == "" {
		*target = snippet
	} else {
		*target = strings.TrimRight(src, "\n") + "\n" + snippet
	}
	*version++
}

func (a *AppV2) unlockedChapters() int {
	n := 0
	for _, ch := range curriculum.Chapters {
		allDone := true
		hasAny := false
		for _, l := range a.levels {
			if l.ChapterIdx == ch.Index {
				hasAny = true
				if !a.save.Cleared[l.ID] {
					allDone = false
					break
				}
			}
		}
		if hasAny && allDone {
			n++
		}
	}
	return n
}

func (a *AppV2) currentSceneState() SceneState {
	lvl := a.level()
	st := SceneState{
		Kind:     lvl.Scene,
		Vars:     a.res.Vars,
		Actions:  a.res.Actions,
		Outputs:  a.res.Outputs,
		Playing:  a.playing,
		Unlocked: a.unlockedChapters(),
	}
	if a.toyIdx >= 0 && a.toyIdx < len(lvl.Toys) {
		st.ToyActive = lvl.Toys[a.toyIdx].Payload
		st.Speech = lvl.Toys[a.toyIdx].Label
	}
	if a.hasRun && len(a.res.Frames) > 0 {
		idx := min(a.stepIdx, len(a.res.Frames)-1)
		f := a.res.Frames[idx]
		st.Frame = &f
		// Only show actions up to the current step while stepping/playing!
		var prefixActs []govm.Action
		for k := 0; k <= idx; k++ {
			if a.res.Frames[k].Action != nil {
				prefixActs = append(prefixActs, *a.res.Frames[k].Action)
			}
		}
		st.Actions = prefixActs
		st.Outputs = f.Outputs
		if !a.playing && idx == len(a.res.Frames)-1 {
			st.Passed = a.passed
			st.Failed = !a.passed
		}
		if a.playing {
			st.Progress = min(1, float32(time.Since(a.stepAt))/float32(a.stepDelay()))
		}
	} else if a.hasRun {
		st.Passed = a.passed
		st.Failed = !a.passed
	}
	return st
}

func (a *AppV2) view(c *ui.Context) {
	c.SetTheme(ui.LightTheme())
	a.tick(c)
	_, h := c.Size()
	pad, gap := float32(16), float32(12)
	if h < 700 {
		pad, gap = 12, 8
	}
	ui.Column(c).Fill().Padding(pad).Gap(gap).Background(toneCanvas).Children(func() {
		a.headerBar(c)
		switch a.mode {
		case ModeDirectory:
			a.directoryView(c)
		case ModeRogue:
			a.roguelikeView(c, pad, gap)
		default:
			a.learnView(c, pad, gap)
		}
	})
}

func (a *AppV2) headerBar(c *ui.Context) {
	ui.Row(c).FillWidth().Height(40).AlignItems(ui.Center).Gap(10).Children(func() {
		ui.Box(c).Size(36, 36).Draw(logo)
		label(c, "ArcChain", 18, toneInk).Bold()
		ui.Box(c).Radius(6).Background(toneTealSoft).Border(1, toneTealEdge).PaddingX(7).PaddingY(3).Children(func() {
			label(c, "Go × 区块链", 11.5, toneTealInk).Bold()
		})
		space(c)
		// Mode Switcher
		ui.Row(c).Padding(3).Radius(10).Background(toneSand).Gap(3).Children(func() {
			tabs := []struct {
				m    AppMode
				name string
			}{
				{ModeLearn, "主线建造"},
				{ModeRogue, "节点守卫战"},
				{ModeDirectory, "课程目录"},
			}
			for _, tab := range tabs {
				active := a.mode == tab.m
				bg, fg, edge := toneSand, toneSub, toneSand
				if active {
					bg, fg, edge = tonePaper, toneTealInk, toneBorder
				}
				if toneButton(c, tab.name, tab.name, bg, fg, edge, 28).Clicked() && !active {
					a.playing = false
					a.mode = tab.m
					if tab.m == ModeRogue && a.rogue == nil {
						a.rogue = roguelike.NewRun()
						a.rogueVersion++
					}
					c.Invalidate()
				}
			}
		})
		space(c)
		// Progress & Crystals pill
		ui.Row(c).Height(34).PaddingX(11).Radius(9).Background(tonePaper).Border(1, toneBorder).AlignItems(ui.Center).Gap(10).Children(func() {
			label(c, fmt.Sprintf("主线 %d/%d", len(a.save.Cleared), len(a.levels)), 12.5, toneTealInk).Font("Consolas").Bold()
			label(c, fmt.Sprintf("💎 %d", a.save.Crystals), 12.5, toneAmberInk).Font("Consolas").Bold()
		})
		spdLabel := []string{"1× 速度", "2× 速度", "4× 速度"}[a.save.SpeedIdx]
		if toneButton(c, "speed", spdLabel, tonePaper, toneSub, toneBorder, 34).Clicked() {
			a.save.SpeedIdx = (a.save.SpeedIdx + 1) % 3
			a.persist()
			c.Invalidate()
		}
	})
}

func (a *AppV2) learnView(c *ui.Context, pad, gap float32) {
	w, h := c.Size()
	lvl := a.level()
	st := a.currentSceneState()

	ui.Row(c).FillWidth().Grow(1).Gap(14).Children(func() {
		// Left Column: 3D Voxel Data Stage + Interactive Toys + Live Variable Watch + Stepper
		ui.Column(c).Grow(1).MinWidth(0).FillHeight().Radius(18).Background(tonePaper).Border(1, toneBorder).Clip().Children(func() {
			ui.Box(c).FillWidth().Grow(1).Clip().Draw(func(p *ui.Painter, r ui.Rect) {
				drawVoxelScene(p, r, st)
			})

			// Optional Pre-Coding Interactive Toy Strip
			if len(lvl.Toys) > 0 {
				ui.Box(c).FillWidth().Height(1).Background(toneBorder)
				ui.Row(c).FillWidth().Background(toneAmberSoft).PaddingX(12).PaddingY(7).AlignItems(ui.Center).Gap(6).Children(func() {
					label(c, "先摸一下现象", 12, toneAmberInk).Bold()
					for i, toy := range lvl.Toys {
						bg, fg, edge := tonePaper, toneAmberInk, toneAmberEdge
						if a.toyIdx == i {
							bg, fg, edge = toneAmberInk, tonePaper, toneAmberInk
						}
						if toneButton(c, fmt.Sprintf("toy-%d", i), toy.Label, bg, fg, edge, 26).Clicked() {
							a.toyIdx = i
							a.hasRun = false
							a.playing = false
							c.Invalidate()
						}
					}
					if a.toyIdx >= 0 && a.toyIdx < len(lvl.Toys) {
						space(c)
						label(c, shortStr(lvl.Toys[a.toyIdx].Detail, 34), 11.5, toneAmberInk).Font("Consolas")
					}
				})
			}

			// Live Variable Watch Strip (Real-time Memory Visualization!)
			ui.Box(c).FillWidth().Height(1).Background(toneBorder)
			ui.Column(c).FillWidth().Background(toneCodeBg).PaddingX(12).PaddingY(8).Gap(6).Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
					label(c, "实时变量监视器", 12, toneTealInk).Bold()
					if a.hasRun && len(a.res.Frames) > 0 {
						idx := min(a.stepIdx, len(a.res.Frames)-1)
						label(c, fmt.Sprintf("第 %d 行 · %s", a.res.Frames[idx].Line, shortStr(a.res.Frames[idx].Narration, 32)), 12, toneSub)
						space(c)
						if toneButton(c, "stepPrev", "‹", tonePaper, toneInk, toneBorder, 24).Disabled(idx == 0).Clicked() {
							a.playing = false
							a.stepIdx = max(0, idx-1)
							c.Invalidate()
						}
						label(c, fmt.Sprintf("%d/%d", idx+1, len(a.res.Frames)), 11.5, toneSub).Font("Consolas").Bold()
						if toneButton(c, "stepNext", "›", tonePaper, toneInk, toneBorder, 24).Disabled(idx >= len(a.res.Frames)-1).Clicked() {
							a.playing = false
							a.stepIdx = min(len(a.res.Frames)-1, idx+1)
							c.Invalidate()
						}
					} else {
						space(c)
						label(c, "点「运行」后，这里实时显示每个变量的当前值", 11.5, toneMuted)
					}
				})
				var vars []govm.VarSnapshot
				if st.Frame != nil {
					vars = st.Frame.Vars
				}
				if len(vars) > 0 {
					ui.Row(c).FillWidth().Wrap().Gap(6).Children(func() {
						for _, vs := range vars {
							bg, fg, edge := tonePaper, toneInk, toneBorder
							if vs.Changed {
								bg, fg, edge = toneAmberSoft, toneAmberInk, toneAmberEdge
							}
							ui.Row(c).Radius(7).Background(bg).Border(1, edge).PaddingX(8).PaddingY(3).Gap(5).AlignItems(ui.Center).Children(func() {
								label(c, vs.Name, 12, toneTealInk).Font("Consolas").Bold()
								label(c, "=", 11.5, toneMuted).Font("Consolas")
								label(c, shortStr(vs.Value, 22), 12, fg).Font("Consolas").Bold()
							})
						}
					})
				}
			})

			// Footer Navigation Strip
			ui.Box(c).FillWidth().Height(1).Background(toneBorder)
			ui.Row(c).FillWidth().Background(toneFooter).PaddingX(14).PaddingY(9).AlignItems(ui.Center).Gap(8).Children(func() {
				if a.save.LevelIdx > 0 && toneButton(c, "prevLvl", "‹ 上一关", tonePaper, toneInk, toneBorder, 28).Clicked() {
					a.enterLevel(a.save.LevelIdx - 1)
					c.Invalidate()
					return
				}
				ui.Box(c).Radius(6).Background(tonePaper).Border(1, toneBorder).PaddingX(8).PaddingY(3).Children(func() {
					label(c, fmt.Sprintf("%s · 第 %02d / %d 关", lvl.ChapterName, lvl.Number, len(a.levels)), 12, toneInk).FontWeight(600)
				})
				if len(st.Outputs) > 0 {
					ui.Box(c).Radius(6).Background(toneTealSoft).Border(1, toneTealEdge).PaddingX(8).PaddingY(3).Children(func() {
						label(c, "输出: "+shortStr(st.Outputs[len(st.Outputs)-1], 18), 12, toneTealInk).Font("Consolas").Bold()
					})
				}
				space(c)
				if a.save.LevelIdx+1 < len(a.levels) && toneButton(c, "skipNext", "下一关 ›", tonePaper, toneSub, toneBorder, 28).Clicked() {
					a.enterLevel(a.save.LevelIdx + 1)
					c.Invalidate()
					return
				}
			})
		})

		// Right Column: Goal + Progressive Coach + Real Go Editor + Syntax Chips + Run/Step CTA
		rightW := max(float32(430), min(w*.44, float32(550)))
		ui.Column(c).Width(rightW).FillHeight().Radius(18).Background(tonePaper).Border(1, toneBorder).Padding(pad).Gap(gap).Children(func() {
			ui.Column(c).FillWidth().Gap(3).Children(func() {
				label(c, fmt.Sprintf("%02d  %s", lvl.Number, lvl.Title), 21, toneInk).Bold()
				label(c, lvl.Goal, 14.5, toneSub).FillWidth().LineHeight(1.4).FontWeight(600)
			})

			a.learnCoachCard(c, h)

			// Editor Header
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
				label(c, "Go 代码工坊", 13, toneInk).Bold()
				label(c, "直接敲代码，或点下方积木插入", 11.5, toneMuted)
				space(c)
				if toneButton(c, "resetCode", "重置", toneSand, toneSub, toneBorder, 26).Clicked() {
					a.code = lvl.Starter
					a.version++
					a.hasRun = false
					a.playing = false
					a.feedback = ""
					c.Invalidate()
				}
			})

			// Code Editor OR Live Step-Highlight View while animating
			if a.playing && len(a.res.Frames) > 0 {
				activeLine := a.res.Frames[min(a.stepIdx, len(a.res.Frames)-1)].Line
				a.renderTraceLines(c, a.code, activeLine)
			} else {
				prev := a.code
				ui.TextArea(c.Key(fmt.Sprintf("v2code-%d-%d", a.save.LevelIdx, a.version)), &a.code).
					FillWidth().Grow(1).MinHeight(95).Font("Consolas").FontSize(14.5).LineHeight(1.42).
					Padding(11).Radius(12).Background(toneCodeBg).Border(1, toneBorder).Placeholder("输入真实 Go 代码…")
				if a.code != prev {
					a.hasRun = false
					a.passed = false
					a.feedback = ""
				}
			}

			// Clickable Real-Go Syntax Chip Tray (Scaffolding without A/B/C guessing!)
			if len(lvl.Chips) > 0 && !a.playing {
				ui.Column(c).FillWidth().Gap(5).Children(func() {
					tipText := "语法积木（点击插入代码）"
					if a.hoverTip != "" {
						tipText = "💡 " + a.hoverTip
					}
					label(c, tipText, 11.5, toneTealInk).FontWeight(600)
					a.hoverTip = ""
					ui.Row(c).FillWidth().Wrap().Gap(6).Children(func() {
						for i, chip := range lvl.Chips {
							e := ui.ButtonBase(c.Key(fmt.Sprintf("chip-%d-%d", a.save.LevelIdx, i))).
								Label(chip.Code).Height(30).PaddingX(9).Radius(8).Border(1, toneBorder).Cursor(ui.CursorPointer).Center()
							bg := tonePaper
							if e.Hovered() {
								bg = toneTealSoft
								a.hoverTip = chip.Tip
							}
							e.Background(bg).Children(func() {
								label(c, chip.Code, 12.5, toneInk).Font("Consolas").Bold()
							})
							if e.Clicked() {
								a.insertChip(&a.code, &a.version, chip.Code)
								a.hasRun = false
								a.feedback = ""
								c.Invalidate()
							}
						}
					})
				})
			}

			// Primary Execution Controls
			ui.Row(c).FillWidth().Gap(8).Children(func() {
				if a.playing {
					if toneButton(c, "stopRun", "■  暂停回放", toneRedInk, tonePaper, toneRedInk, 42).Grow(1).Clicked() {
						a.playing = false
						c.Invalidate()
					}
				} else {
					runLbl := "▶  运行并观察"
					if a.passed {
						runLbl = "↻  再看一次"
					}
					if toneButton(c, "runV2", runLbl, tonePrimary, tonePaper, tonePrimaryDk, 42).Grow(2).Clicked() {
						a.runLevel(false)
						c.Invalidate()
					}
					if toneButton(c, "stepV2", "单步", tonePaper, toneInk, toneBorder, 42).Clicked() {
						if !a.hasRun || len(a.res.Frames) == 0 {
							a.runLevel(true)
						} else if a.stepIdx+1 < len(a.res.Frames) {
							a.stepIdx++
						} else {
							a.stepIdx = 0
						}
						c.Invalidate()
					}
					if a.passed && a.save.LevelIdx+1 < len(a.levels) {
						if toneButton(c, "nextV2", "下一关  →", toneGreen, tonePaper, toneGreen, 42).Grow(2).Clicked() {
							a.enterLevel(a.save.LevelIdx + 1)
							c.Invalidate()
						}
					}
				}
			})
		})
	})
}

func (a *AppV2) learnCoachCard(c *ui.Context, winH float32) {
	lvl := a.level()
	badge, title, body := "概念直觉", "先理解再动手", lvl.Concept
	fg, bg, edge, tagBg := toneTealInk, toneTealSoft, toneTealEdge, hue("#d7ede7")

	if a.playing && len(a.res.Frames) > 0 {
		f := a.res.Frames[min(a.stepIdx, len(a.res.Frames)-1)]
		badge, title, body = "执行中", fmt.Sprintf("第 %d 行", f.Line), f.Narration
	} else if a.hasRun && a.passed {
		badge, title, body = "通关 ✓", "本关掌握！+20 晶石", a.feedback
		fg, bg, edge, tagBg = toneGreenInk, toneGreenSoft, toneGreenEdge, hue("#d7edd2")
	} else if a.hasRun && !a.passed {
		badge, title, body = "诊断反馈", "还差一点点", a.feedback
		fg, bg, edge, tagBg = toneRedInk, toneRedSoft, toneRedEdge, hue("#f7d8d3")
	} else if a.hintStep > 0 {
		fg, bg, edge, tagBg = toneAmberInk, toneAmberSoft, toneAmberEdge, hue("#f7e3b0")
		switch a.hintStep {
		case 1:
			badge, title, body = "提示 1/3", "思路引导", lvl.Hints[0]
		case 2:
			badge, title, body = "提示 2/3", "语法要点", lvl.Hints[1]
		default:
			badge, title, body = "参考写法", "可以直接填入运行观察", lvl.Solution
		}
	}

	maxH := float32(72)
	if winH < 700 {
		maxH = 56
	}
	ui.Column(c).FillWidth().Gap(5).Background(bg).Border(1.2, edge).Radius(12).Padding(10).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(7).Children(func() {
			ui.Box(c).Radius(6).Background(tagBg).PaddingX(7).PaddingY(3).Children(func() {
				label(c, badge, 11, fg).Bold()
			})
			label(c, title, 13.5, fg).Bold().Grow(1).MinWidth(0)
			if !a.playing && !a.passed {
				if a.hintStep == 3 {
					if toneButton(c, "applySol", "填入示范", tonePaper, fg, edge, 26).Clicked() {
						a.code = lvl.Solution
						a.version++
						a.hasRun = false
						a.hintStep = 0
						c.Invalidate()
					}
				}
				btnLbl := []string{"提示 1/3", "再提示", "看参考", "收起"}[a.hintStep]
				if toneButton(c, "hintBtn", btnLbl, tonePaper, fg, edge, 26).Clicked() {
					a.hasRun = false
					a.hintStep = (a.hintStep + 1) % 4
					c.Invalidate()
				}
			}
		})
		ui.Scroll(c.Key(badge + title)).FillWidth().MaxHeight(maxH).Children(func() {
			if a.hintStep == 3 && !a.hasRun {
				label(c, body, 12.5, fg).Font("Consolas").FillWidth().LineHeight(1.38)
			} else {
				note(c, body, fg)
			}
		})
	})
}

func (a *AppV2) renderTraceLines(c *ui.Context, src string, activeLine int) {
	ui.Scroll(c.Key("traceV2")).FillWidth().Grow(1).MinHeight(95).Gap(2).Padding(10).Background(toneCodeBg).Border(1, toneBorder).Radius(12).Children(func() {
		for i, line := range strings.Split(src, "\n") {
			hot := i+1 == activeLine
			bg, ink, numCol := toneCodeBg, toneInk, toneMuted
			if hot {
				bg, ink, numCol = toneTealSoft, toneTealInk, tonePrimary
			}
			row := ui.Row(c).FillWidth().PaddingX(8).PaddingY(4).Radius(7).Background(bg).Gap(10).AlignItems(ui.Center).Children(func() {
				label(c, fmt.Sprintf("%02d", i+1), 12, numCol).Font("Consolas").Bold()
				label(c, strings.ReplaceAll(line, "\t", "  "), 14.5, ink).Font("Consolas").Grow(1).MinWidth(0)
			})
			if hot {
				row.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollCenter})
			}
		}
	})
}

func (a *AppV2) roguelikeView(c *ui.Context, pad, gap float32) {
	if a.rogue == nil {
		a.rogue = roguelike.NewRun()
	}
	r := a.rogue
	w, _ := c.Size()
	wave := r.CurrentWave()

	st := SceneState{
		Kind:     wave.Scene,
		Vars:     r.LastResult.Vars,
		Actions:  r.LastResult.Actions,
		Passed:   r.Won || r.Choosing,
		Failed:   r.Lost,
		Unlocked: a.unlockedChapters(),
	}
	if r.Choosing {
		st.Speech = "守住这一波了！挑一张强化卡！"
	} else if r.Won {
		st.Speech = "全波次守卫大捷！"
	} else if r.Lost {
		st.Speech = "节点失守，重启再来！"
	} else {
		st.Speech = wave.Title
	}

	ui.Row(c).FillWidth().Grow(1).Gap(14).Children(func() {
		// Left Column: 3D Node Defense Stage + Wave Samples + Run HUD
		ui.Column(c).Grow(1).MinWidth(0).FillHeight().Radius(18).Background(tonePaper).Border(1, toneBorder).Clip().Children(func() {
			ui.Box(c).FillWidth().Grow(1).Clip().Draw(func(p *ui.Painter, rect ui.Rect) {
				drawVoxelScene(p, rect, st)
			})
			// Incoming Attack Samples Box
			ui.Box(c).FillWidth().Height(1).Background(toneBorder)
			ui.Column(c).FillWidth().Background(toneCodeBg).Padding(12).Gap(6).Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
					label(c, "本波攻击样本验证", 12.5, toneTealInk).Bold()
					space(c)
					if r.HasLens {
						label(c, "🔍 透视镜已激活", 11.5, toneAmberInk).Bold()
					}
				})
				ui.Row(c).FillWidth().Wrap().Gap(6).Children(func() {
					for i, tc := range wave.Cases {
						bg, fg, edge, icon := tonePaper, toneInk, toneBorder, "•"
						if i < len(r.LastCasePass) {
							if r.LastCasePass[i] {
								bg, fg, edge, icon = toneGreenSoft, toneGreenInk, toneGreenEdge, "✓"
							} else {
								bg, fg, edge, icon = toneRedSoft, toneRedInk, toneRedEdge, "✗"
							}
						}
						txt := fmt.Sprintf("%s %s", icon, tc.Label)
						if r.HasLens || i == 0 {
							txt += " (" + tc.Summary + ")"
						}
						ui.Box(c).Radius(7).Background(bg).Border(1, edge).PaddingX(8).PaddingY(4).Children(func() {
							label(c, txt, 11.5, fg).Font("Consolas").FontWeight(600)
						})
					}
				})
			})
			// Roguelike HUD Footer
			ui.Box(c).FillWidth().Height(1).Background(toneBorder)
			ui.Row(c).FillWidth().Background(toneFooter).PaddingX(14).PaddingY(9).AlignItems(ui.Center).Gap(10).Children(func() {
				hearts := strings.Repeat("♥", r.Lives) + strings.Repeat("♡", max(0, r.MaxLives-r.Lives))
				label(c, "生命 "+hearts, 13, toneRedInk).Bold()
				if r.Shields > 0 {
					label(c, fmt.Sprintf("🛡×%d", r.Shields), 13, toneTealInk).Bold()
				}
				label(c, fmt.Sprintf("波次 %d/%d", r.WaveIdx+1, r.TotalWaves), 12.5, toneInk).Font("Consolas").Bold()
				label(c, fmt.Sprintf("本局 💎 %d", r.Crystals), 12.5, toneAmberInk).Font("Consolas").Bold()
				space(c)
				label(c, "强化: "+shortStr(r.RelicNames(), 22), 11.5, toneSub)
			})
		})

		// Right Column: Relic Pick / Victory / Defeat / Wave Defense Coding
		rightW := max(float32(430), min(w*.44, float32(550)))
		ui.Column(c).Width(rightW).FillHeight().Radius(18).Background(tonePaper).Border(1, toneBorder).Padding(pad).Gap(gap).Children(func() {
			if r.Won || r.Lost {
				title := "🎉 节点守卫大捷！"
				col := toneGreenInk
				if r.Lost {
					title = "💥 节点防线被攻破"
					col = toneRedInk
				}
				label(c, title, 22, col).Bold()
				note(c, r.Feedback, toneInk)
				ui.Column(c).FillWidth().Radius(12).Background(toneCodeBg).Border(1, toneBorder).Padding(14).Gap(6).Children(func() {
					label(c, fmt.Sprintf("守住波次：%d / %d", r.WaveIdx+1, r.TotalWaves), 14, toneInk).Bold()
					label(c, fmt.Sprintf("本局收获晶石：💎 %d", r.Crystals), 14, toneAmberInk).Bold()
					label(c, "携带强化："+r.RelicNames(), 13, toneSub)
				})
				space(c)
				if toneButton(c, "newRogue", "再来一局（全新随机波次）", tonePrimary, tonePaper, tonePrimaryDk, 44).FillWidth().Clicked() {
					a.rogue = roguelike.NewRun()
					a.rogueVersion++
					a.rogueHint = false
					c.Invalidate()
				}
				return
			}

			if r.Choosing {
				label(c, "选择一张肉鸽强化卡", 21, toneTealInk).Bold()
				label(c, r.Feedback+"  选好后立刻进入下一波！", 14, toneSub)
				for idx, rel := range r.Offer {
					e := ui.ButtonBase(c.Key(fmt.Sprintf("relic-%d", idx))).Label(rel.Name).FillWidth().Padding(13).Radius(12).Border(1.3, toneBorder).Cursor(ui.CursorPointer)
					bg := toneCodeBg
					if e.Hovered() {
						bg = toneTealSoft
					}
					e.Background(bg).Children(func() {
						ui.Column(c).FillWidth().Gap(4).Children(func() {
							ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
								ui.Box(c).Radius(6).Background(toneAmberSoft).Border(1, toneAmberEdge).PaddingX(7).PaddingY(2).Children(func() {
									label(c, rel.Tag, 11, toneAmberInk).Bold()
								})
								label(c, rel.Name, 16, toneInk).Bold()
							})
							note(c, rel.Desc, toneSub)
						})
					})
					if e.Clicked() {
						r.PickRelic(idx)
						a.rogueVersion++
						a.rogueHint = false
						c.Invalidate()
						return
					}
				}
				return
			}

			// Active Wave Coding Panel
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				label(c, wave.Title, 20, toneInk).Bold()
				space(c)
				if toneButton(c, "restartRogue", "重开", toneSand, toneSub, toneBorder, 28).Clicked() {
					a.rogue = roguelike.NewRun()
					a.rogueVersion++
					a.rogueHint = false
					c.Invalidate()
				}
			})
			label(c, wave.Threat, 13.5, toneRedInk).FillWidth().FontWeight(600)

			// Wave Goal / Feedback Card
			cBg, cFg, cEdge := toneTealSoft, toneTealInk, toneTealEdge
			cBody := wave.Goal
			if r.Feedback != "" {
				cBg, cFg, cEdge = toneRedSoft, toneRedInk, toneRedEdge
				cBody = r.Feedback
			} else if r.HasHintChip || a.rogueHint {
				cBg, cFg, cEdge = toneAmberSoft, toneAmberInk, toneAmberEdge
				cBody = wave.Goal + "\n提示：" + wave.Hint
			}
			ui.Column(c).FillWidth().Background(cBg).Border(1.2, cEdge).Radius(12).Padding(10).Gap(5).Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
					label(c, "防御目标", 13, cFg).Bold()
					space(c)
					if !r.HasHintChip && !a.rogueHint && toneButton(c, "rHint", "看思路提示", tonePaper, cFg, cEdge, 24).Clicked() {
						a.rogueHint = true
						c.Invalidate()
					}
				})
				note(c, cBody, cFg)
			})

			ui.TextArea(c.Key(fmt.Sprintf("rogue-%d-%d", r.WaveIdx, a.rogueVersion)), &r.Code).
				FillWidth().Grow(1).MinHeight(95).Font("Consolas").FontSize(14.5).LineHeight(1.4).
				Padding(11).Radius(12).Background(toneCodeBg).Border(1, toneBorder)

			if len(wave.Chips) > 0 {
				ui.Row(c).FillWidth().Wrap().Gap(6).Children(func() {
					for i, chip := range wave.Chips {
						if toneButton(c, fmt.Sprintf("rchip-%d-%d", r.WaveIdx, i), chip.Code, tonePaper, toneInk, toneBorder, 28).Clicked() {
							a.insertChip(&r.Code, &a.rogueVersion, chip.Code)
							c.Invalidate()
						}
					}
				})
			}

			if toneButton(c, "deployWave", "⚡  部署 Go 防线（验证全部样本）", tonePrimary, tonePaper, tonePrimaryDk, 44).FillWidth().Clicked() {
				passed, _ := r.Submit(r.Code)
				if passed {
					a.save.Crystals += wave.Reward
					if wave.Number > a.save.BestWave {
						a.save.BestWave = wave.Number
					}
					a.persist()
				}
				c.Invalidate()
			}
		})
	})
}

func (a *AppV2) directoryView(c *ui.Context) {
	ui.Scroll(c.Key("dirV2")).FillWidth().Grow(1).Radius(18).Background(tonePaper).Border(1, toneBorder).Padding(20).Gap(16).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Column(c).Gap(2).Children(func() {
				label(c, "6 大体素岛屿 · 28 关主线课程", 20, toneInk).Bold()
				label(c, fmt.Sprintf("已解锁岛屿建筑 %d / 6 · 每关通关后岛屿背景会永久升起新建筑", a.unlockedChapters()), 13, toneSub)
			})
			space(c)
			if toneButton(c, "goRogue", "⚔ 前往节点守卫战", toneAmberSoft, toneAmberInk, toneAmberEdge, 34).Clicked() {
				if a.rogue == nil {
					a.rogue = roguelike.NewRun()
				}
				a.mode = ModeRogue
				c.Invalidate()
			}
		})

		for _, ch := range curriculum.Chapters {
			var chLevels []curriculum.Level
			doneCount := 0
			for _, l := range a.levels {
				if l.ChapterIdx == ch.Index {
					chLevels = append(chLevels, l)
					if a.save.Cleared[l.ID] {
						doneCount++
					}
				}
			}
			ui.Column(c).FillWidth().Radius(14).Background(toneCodeBg).Border(1, toneBorder).Padding(14).Gap(10).Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
					label(c, ch.Name, 16, toneInk).Bold()
					label(c, ch.Subtitle, 13, toneSub)
					space(c)
					bld := "待解锁建筑：" + ch.Building
					bldCol := toneMuted
					if doneCount == len(chLevels) && len(chLevels) > 0 {
						bld = "✓ 已建成：" + ch.Building
						bldCol = toneGreenInk
					}
					label(c, bld, 12, bldCol).FontWeight(600)
					label(c, fmt.Sprintf("%d / %d", doneCount, len(chLevels)), 12.5, toneTealInk).Font("Consolas").Bold()
				})
				ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
					for _, l := range chLevels {
						bg, fg, edge := tonePaper, toneInk, toneBorder
						mark := ""
						if a.save.Cleared[l.ID] {
							bg, fg, edge = toneGreenSoft, toneGreenInk, toneGreenEdge
							mark = " ✓"
						}
						if a.save.LevelIdx == l.Number-1 {
							bg, fg, edge = tonePrimary, tonePaper, tonePrimaryDk
						}
						txt := fmt.Sprintf("%02d %s%s", l.Number, l.Title, mark)
						if toneButton(c, l.ID, txt, bg, fg, edge, 34).Clicked() {
							a.enterLevel(l.Number - 1)
							c.Invalidate()
							return
						}
					}
				})
			})
		}

		// Optional Custom JSON Packs section if present
		var extras []curriculum.Level
		for _, l := range a.levels {
			if l.ChapterIdx >= len(curriculum.Chapters) {
				extras = append(extras, l)
			}
		}
		if len(extras) > 0 {
			ui.Column(c).FillWidth().Radius(14).Background(toneTealSoft).Border(1, toneTealEdge).Padding(14).Gap(8).Children(func() {
				label(c, "扩展 JSON 课程包", 15, toneTealInk).Bold()
				ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
					for _, l := range extras {
						if toneButton(c, l.ID, fmt.Sprintf("%02d %s", l.Number, l.Title), tonePaper, toneInk, toneBorder, 34).Clicked() {
							a.enterLevel(l.Number - 1)
							c.Invalidate()
							return
						}
					}
				})
			})
		}
	})
}
