package main

import (
	"arcchain/internal/bench"
	"arcchain/internal/invasion"
	"fmt"
	"strconv"

	"github.com/egoist/mygo/ui"
)

func formatOps(ops float64) string {
	switch {
	case ops >= 1e9:
		return fmt.Sprintf("%.2f G ops/s", ops/1e9)
	case ops >= 1e6:
		return fmt.Sprintf("%.1f M ops/s", ops/1e6)
	case ops >= 1e3:
		return fmt.Sprintf("%.1f K ops/s", ops/1e3)
	case ops > 0:
		return fmt.Sprintf("%.0f ops/s", ops)
	default:
		return "--"
	}
}

func drawTelemetryDeck(c *ui.Context, w invasion.Wave, rep *bench.Report, hasEscapeTech, hasCacheTech bool) {
	ui.Column(c).FillWidth().Background(colDeckBg).Padding(11).Gap(8).Children(func() {
		// 3 Compact Bare-Metal Hardware Metric Cards
		ui.Row(c).FillWidth().Gap(8).Children(func() {
			// 1. LATENCY / THROUGHPUT
			latVal, latSub, latCol := "-- ns/op", "等待实机压测", colMuted
			latFrac := float32(0)
			if rep != nil && rep.NsPerOp > 0 {
				latVal = fmt.Sprintf("%.1f ns/op", rep.NsPerOp)
				latSub = formatOps(rep.OpsPerSec)
				if rep.NsPerOp <= w.SLA.GoldNs {
					latCol = colAmber
					latFrac = 1
				} else if rep.NsPerOp <= w.SLA.SilverNs {
					latCol = colEmerald
					latFrac = 0.72
				} else if rep.Passed {
					latCol = colCyan
					latFrac = 0.45
				} else {
					latCol = colCrimson
					latFrac = 0.22
				}
			}
			metricCard(c, "CPU 延迟", latVal, latSub, latCol, latFrac)

			// 2. HEAP ALLOCS / GC STW
			allocVal, allocSub, allocCol := "-- allocs", "堆分配与 GC 风险", colMuted
			allocFrac := float32(0)
			if rep != nil && rep.Compiled && rep.Passed {
				allocVal = fmt.Sprintf("%d allocs · %d B", rep.AllocsPerOp, rep.BytesPerOp)
				if rep.AllocsPerOp == 0 && rep.BytesPerOp == 0 {
					allocSub = "ZERO-ALLOC ✓ 无 STW"
					allocCol = colEmerald
					allocFrac = 1.0
				} else {
					allocSub = "⚠ 触发堆分配 / GC 停顿"
					allocCol = colCrimson
					allocFrac = max(0.15, 1-rep.GCStwRisk)
				}
			}
			metricCard(c, "堆分配 / GC", allocVal, allocSub, allocCol, allocFrac)

			// 3. L1 CACHE / HARDWARE ARCHITECTURE
			archTitle, archVal, archSub, archCol := "L1 缓存效率", "--", w.MiddlewareTag, colMuted
			archFrac := float32(0)
			if rep != nil && rep.Compiled {
				archFrac = rep.CacheHitEst
				if szStr := rep.Metrics["slot_size"]; szStr != "" {
					sz, _ := strconv.Atoi(szStr)
					archTitle = "64B 缓存行隔离"
					archVal = fmt.Sprintf("Slot = %d B", sz)
					if sz >= 64 {
						archSub = "✓ 独立缓存行 · 无伪共享"
						archCol = colEmerald
						archFrac = 1
					} else {
						archSub = "⚠ 多核挤同线 · MESI 抖动"
						archCol = colCrimson
						archFrac = 0.22
					}
				} else if rep.StructSize > 0 && len(rep.Layout) > 0 {
					archTitle = "结构体对齐"
					archVal = fmt.Sprintf("%d B (空洞 %d B)", rep.StructSize, rep.PaddingBytes)
					if rep.StructSize <= w.SLA.MaxStructSz {
						archSub = "✓ 极致紧致布局"
						archCol = colAmber
						archFrac = 1
					} else {
						archSub = "⚠ 字段对齐浪费缓存"
						archCol = colCrimson
						archFrac = 0.45
					}
				} else if mem := rep.Metrics["bloom_mem"]; mem != "" {
					archTitle = "L1d 驻留内存"
					archVal = mem
					archSub = "误判率 " + rep.Metrics["fp_rate"]
					archCol = colEmerald
					if !rep.Passed {
						archCol = colCrimson
					}
				} else if up := rep.Metrics["upstream_calls"]; up != "" {
					archTitle = "惊群归并"
					archVal = "上游 " + up + " 次"
					if up == "1" {
						archSub = "✓ 64并发归并为 1 次"
						archCol = colAmber
						archFrac = 1
					} else {
						archSub = "⚠ 惊群击穿上游！"
						archCol = colCrimson
						archFrac = 0.12
					}
				} else if rep.Passed {
					archVal = fmt.Sprintf("%.0f%% L1 契合", rep.CacheHitEst*100)
					archSub = rep.Tier.Label()
					archCol = colCyan
					if rep.Tier == bench.TierGold {
						archCol = colAmber
					}
				}
			}
			metricCard(c, archTitle, archVal, archSub, archCol, archFrac)
		})

		// 4. Live Hardware Byte-Layout / 8-Core Cache-Line Visualizer Bar!
		if rep != nil && rep.Compiled {
			if len(rep.Layout) > 0 && rep.StructSize > 0 {
				drawStructByteBar(c, rep.Layout, rep.StructSize, hasCacheTech)
			} else if szStr := rep.Metrics["slot_size"]; szStr != "" {
				sz, _ := strconv.Atoi(szStr)
				drawCacheLineBar(c, sz)
			} else if len(rep.Escapes) > 0 && rep.AllocsPerOp > 0 {
				first := rep.Escapes[0]
				tag := fmt.Sprintf("⚠ 逃逸分析 (-gcflags=-m)  L%d: %s", first.Line, first.Reason)
				if !hasEscapeTech && len(rep.Escapes) > 1 {
					tag += fmt.Sprintf("（共 %d 处，武器库可解锁全量雷达）", len(rep.Escapes))
				}
				ui.Row(c).FillWidth().Radius(7).Background(colCrimsonSoft).Border(1, colCrimsonEdge).PaddingX(9).PaddingY(5).Children(func() {
					ui.Text(c, tag).Font("Consolas").FontSize(11.5).TextColor(colCrimson).Grow(1).MinWidth(0)
				})
			}
		}
	})
}

func metricCard(c *ui.Context, title, value, sub string, col ui.Color, frac float32) {
	ui.Column(c).Grow(1).MinWidth(0).Radius(10).Background(colPanel).Border(1, colBorder).Padding(9).Gap(4).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Text(c, title).FontSize(11).TextColor(colSub).Bold()
			ui.Box(c).Grow(1)
		})
		ui.Text(c, value).Font("Consolas").FontSize(14).TextColor(col).Bold()
		ui.Box(c).FillWidth().Height(4).Radius(2).Background(colPanelAlt).Draw(func(p *ui.Painter, r ui.Rect) {
			if frac > 0 {
				r.W = max(4, r.W*min(1, frac))
				p.Fill(r, col, 2)
			}
		})
		ui.Text(c, sub).FontSize(10.5).TextColor(colMuted)
	})
}

// drawStructByteBar renders EVERY byte of a Go struct: emerald/cyan for field data, crimson for wasted padding holes!
func drawStructByteBar(c *ui.Context, spans []bench.FieldSpan, total int, detailed bool) {
	ui.Column(c).FillWidth().Radius(8).Background(colPanel).Border(1, colBorder).Padding(8).Gap(5).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Text(c, fmt.Sprintf("布局 %dB（红=Padding 空洞）", total)).FontSize(11).TextColor(colSub).Bold()
			ui.Box(c).Grow(1)
			if detailed {
				ui.Text(c, fmt.Sprintf("64B 装 %.1f 个", 64.0/float64(total))).Font("Consolas").FontSize(11).TextColor(colAmber)
			}
		})
		ui.Box(c).FillWidth().Height(18).Draw(func(p *ui.Painter, r ui.Rect) {
			if total <= 0 {
				return
			}
			// Build byte map: -1 = padding hole, >=0 = field index
			owner := make([]int, total)
			for i := range owner {
				owner[i] = -1
			}
			for fi, sp := range spans {
				for b := sp.Offset; b < sp.Offset+sp.Size && b < total; b++ {
					owner[b] = fi
				}
			}
			palette := []ui.Color{colCyan, colEmerald, colViolet, colAmber, ui.Hex("#38bdf8")}
			bw := r.W / float32(total)
			for b := 0; b < total; b++ {
				col := colCrimson.Alpha(0.85)
				if owner[b] >= 0 {
					col = palette[owner[b]%len(palette)]
				}
				p.Fill(ui.Rect{X: r.X + float32(b)*bw + 0.5, Y: r.Y, W: max(2, bw-1.2), H: r.H}, col, 2)
			}
		})
	})
}

// drawCacheLineBar visualizes CPU L1 64-byte cache-line contention vs clean isolation across 8 cores!
func drawCacheLineBar(c *ui.Context, slotSize int) {
	isolated := slotSize >= 64
	bg, edge, fg := colCrimsonSoft, colCrimsonEdge, colCrimson
	msg := fmt.Sprintf("8 核挤在 %dB 共享单条 64B Cache Line → MESI 抖动", slotSize*8)
	if isolated {
		bg, edge, fg = colEmeraldSoft, colEmeraldEdge, colEmerald
		msg = fmt.Sprintf("每核独占 %dB 缓存行（总 %dB）→ 8 核 L1 零冲突", slotSize, slotSize*8)
	}
	ui.Column(c).FillWidth().Radius(8).Background(bg).Border(1, edge).Padding(8).Gap(5).Children(func() {
		ui.Text(c, msg).FontSize(11).TextColor(fg).Bold()
		ui.Box(c).FillWidth().Height(14).Draw(func(p *ui.Painter, r ui.Rect) {
			gap := float32(4)
			cw := (r.W - 7*gap) / 8
			for i := 0; i < 8; i++ {
				col := colCrimson
				if isolated {
					col = colEmerald
				}
				box := ui.Rect{X: r.X + float32(i)*(cw+gap), Y: r.Y, W: cw, H: r.H}
				p.Fill(box, col.Alpha(0.85), 3)
				p.Text(box.X+4, box.Y+1, fmt.Sprintf("P%d", i), 10, colSpaceBg)
			}
		})
	})
}
