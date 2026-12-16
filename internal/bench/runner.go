// Package bench compiles, stress-tests, micro-benchmarks, and runs escape analysis
// on learner Go code using the real Go toolchain.
package bench

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

type Tier int

const (
	TierFail Tier = iota
	TierBronze
	TierSilver
	TierGold
)

func (t Tier) Label() string {
	switch t {
	case TierBronze:
		return "BRONZE"
	case TierSilver:
		return "SILVER"
	case TierGold:
		return "GOLD OVERDRIVE"
	default:
		return "BREACHED"
	}
}

type FieldSpan struct {
	Name   string
	Type   string
	Offset int
	Size   int
}

type EscapeNote struct {
	Line   int
	Reason string
}

type SLA struct {
	BronzeNs     float64
	SilverNs     float64
	GoldNs       float64
	SilverAllocs int64 // -1 means ignore
	GoldAllocs   int64 // -1 means ignore
	MaxStructSz  int   // >0 enforces unsafe.Sizeof ceiling for GOLD
	MinSlotSz    int   // >0 enforces cache-line padded slot size >= MinSlotSz for GOLD
}

type Report struct {
	Compiled     bool
	Passed       bool
	Tier         Tier
	NsPerOp      float64
	BytesPerOp   int64
	AllocsPerOp  int64
	OpsPerSec    float64
	StructSize   int
	OptimalSize  int
	PaddingBytes int
	Layout       []FieldSpan
	Escapes      []EscapeNote
	Metrics      map[string]string
	CompileErr   string
	FailReason   string
	RawBench     string
	DurationMs   int64
	GCStwRisk    float32 // 0..1 visual GC pause intensity
	CacheHitEst  float32 // 0..1 visual L1 cache locality score
}

// Engine reuses a single warm module workspace so stdlib packages stay cached.
type Engine struct {
	mu      sync.Mutex
	workDir string
	goPath  string
}

func NewEngine() *Engine {
	p, _ := exec.LookPath("go")
	return &Engine{goPath: p}
}

func (e *Engine) Available() bool {
	return e.goPath != ""
}

func (e *Engine) ensureWorkspace() (string, error) {
	if e.workDir != "" {
		if _, err := os.Stat(filepath.Join(e.workDir, "go.mod")); err == nil {
			return e.workDir, nil
		}
	}
	dir := filepath.Join(os.TempDir(), "gopher-planet-defense")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	mod := "module gopherplanet/defense\n\ngo 1.21\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(mod), 0600); err != nil {
		return "", err
	}
	e.workDir = dir
	return dir, nil
}

// Evaluate compiles solutionCode + harnessTestCode, runs correctness tests,
// real testing.B micro-benchmarks, and real -gcflags=-m escape analysis.
func (e *Engine) Evaluate(solutionCode, harnessTestCode string, sla SLA) Report {
	e.mu.Lock()
	defer e.mu.Unlock()

	start := time.Now()
	rep := Report{Metrics: map[string]string{}}

	if e.goPath == "" {
		rep.CompileErr = "未检测到本机 Go 编译器（请确保 go 在 PATH 中）。"
		return rep
	}

	dir, err := e.ensureWorkspace()
	if err != nil {
		rep.CompileErr = "无法创建压测沙箱目录: " + err.Error()
		return rep
	}

	// Clean any stray .go files before writing current wave.
	if entries, err := os.ReadDir(dir); err == nil {
		for _, ent := range entries {
			if strings.HasSuffix(ent.Name(), ".go") {
				_ = os.Remove(filepath.Join(dir, ent.Name()))
			}
		}
	}

	solPath := filepath.Join(dir, "solution.go")
	testPath := filepath.Join(dir, "defense_test.go")
	if err := os.WriteFile(solPath, []byte(solutionCode), 0600); err != nil {
		rep.CompileErr = err.Error()
		return rep
	}
	if err := os.WriteFile(testPath, []byte(harnessTestCode), 0600); err != nil {
		rep.CompileErr = err.Error()
		return rep
	}

	// 1. Run correctness tests + real testing.B micro-benchmark with alloc tracking.
	out, err := e.runGo(dir, 14*time.Second,
		"test", "-v", "-run=^TestDefense$", "-bench=^BenchmarkDefense$",
		"-benchmem", "-benchtime=110ms", "-count=1", "-timeout=10s", ".",
	)
	rep.DurationMs = time.Since(start).Milliseconds()
	rep.RawBench = out

	parseCustomMarkers(out, &rep)

	if err != nil {
		if strings.Contains(out, "[build failed]") || strings.Contains(out, "syntax error") || strings.Contains(out, "undefined:") || strings.Contains(out, "cannot use") {
			rep.Compiled = false
			rep.CompileErr = cleanCompilerError(out)
			return rep
		}
		rep.Compiled = true
		rep.Passed = false
		if rep.FailReason == "" {
			rep.FailReason = extractTestFailure(out)
		}
		return rep
	}

	rep.Compiled = true
	rep.Passed = true
	parseBenchLine(out, &rep)

	// 2. Run real Go escape analysis (-gcflags="-m") on solution.go!
	escOut, _ := e.runGo(dir, 6*time.Second, "build", "-gcflags=-m", "-o", os.DevNull, "solution.go")
	rep.Escapes = parseEscapes(escOut)

	// 3. Score Bronze / Silver / Gold tier + compute hardware telemetry indicators.
	rep.Tier = scoreTier(&rep, sla)
	computeVisualTelemetry(&rep, sla)
	return rep
}

func (e *Engine) runGo(dir string, timeout time.Duration, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, e.goPath, args...)
	cmd.Dir = dir
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOWORK=off", "GOPROXY=off", "GOTOOLCHAIN=local")
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	if ctx.Err() != nil {
		return "运行超时（检查死循环或死锁）。", ctx.Err()
	}
	return buf.String(), err
}

var benchRe = regexp.MustCompile(`BenchmarkDefense(?:-\d+)?\s+\d+\s+([0-9.]+)\s+ns/op\s+(\d+)\s+B/op\s+(\d+)\s+allocs/op`)

func parseBenchLine(out string, rep *Report) {
	m := benchRe.FindStringSubmatch(out)
	if len(m) != 4 {
		return
	}
	rep.NsPerOp, _ = strconv.ParseFloat(m[1], 64)
	rep.BytesPerOp, _ = strconv.ParseInt(m[2], 10, 64)
	rep.AllocsPerOp, _ = strconv.ParseInt(m[3], 10, 64)
	if rep.NsPerOp > 0 {
		rep.OpsPerSec = 1e9 / rep.NsPerOp
	}
}

func parseCustomMarkers(out string, rep *Report) {
	for _, raw := range strings.Split(strings.ReplaceAll(out, "\r", ""), "\n") {
		line := strings.TrimSpace(raw)
		if idx := strings.Index(line, "@METRIC "); idx >= 0 {
			kv := strings.SplitN(line[idx+8:], "=", 2)
			if len(kv) == 2 {
				rep.Metrics[strings.TrimSpace(kv[0])] = strings.TrimSpace(kv[1])
				switch strings.TrimSpace(kv[0]) {
				case "struct_size":
					rep.StructSize, _ = strconv.Atoi(strings.TrimSpace(kv[1]))
				case "optimal_size":
					rep.OptimalSize, _ = strconv.Atoi(strings.TrimSpace(kv[1]))
				case "padding_bytes":
					rep.PaddingBytes, _ = strconv.Atoi(strings.TrimSpace(kv[1]))
				}
			}
		} else if idx := strings.Index(line, "@LAYOUT "); idx >= 0 {
			parts := strings.Split(line[idx+8:], ":")
			if len(parts) >= 4 {
				off, _ := strconv.Atoi(parts[2])
				sz, _ := strconv.Atoi(parts[3])
				rep.Layout = append(rep.Layout, FieldSpan{
					Name:   parts[0],
					Type:   parts[1],
					Offset: off,
					Size:   sz,
				})
			}
		} else if idx := strings.Index(line, "@FAIL "); idx >= 0 {
			rep.FailReason = strings.TrimSpace(line[idx+6:])
		}
	}
}

var escapeRe = regexp.MustCompile(`solution\.go:(\d+):\d+:\s*(.+)$`)

func parseEscapes(out string) []EscapeNote {
	var notes []EscapeNote
	seen := map[string]bool{}
	for _, raw := range strings.Split(strings.ReplaceAll(out, "\r", ""), "\n") {
		if !strings.Contains(raw, "escapes to heap") && !strings.Contains(raw, "moved to heap") && !strings.Contains(raw, "inlining call") {
			continue
		}
		m := escapeRe.FindStringSubmatch(raw)
		if len(m) != 3 {
			continue
		}
		reason := strings.TrimSpace(m[2])
		if strings.Contains(reason, "inlining call") {
			continue
		}
		key := m[1] + ":" + reason
		if seen[key] {
			continue
		}
		seen[key] = true
		ln, _ := strconv.Atoi(m[1])
		notes = append(notes, EscapeNote{Line: ln, Reason: reason})
		if len(notes) >= 6 {
			break
		}
	}
	return notes
}

func scoreTier(rep *Report, sla SLA) Tier {
	if !rep.Passed {
		return TierFail
	}
	// Check structural / hardware constraints if specified
	structOK := true
	if sla.MaxStructSz > 0 && rep.StructSize > sla.MaxStructSz {
		structOK = false
	}
	slotOK := true
	if sla.MinSlotSz > 0 {
		if v, err := strconv.Atoi(rep.Metrics["slot_size"]); err != nil || v < sla.MinSlotSz {
			slotOK = false
		}
	}

	goldAllocsOK := sla.GoldAllocs < 0 || rep.AllocsPerOp <= sla.GoldAllocs
	silverAllocsOK := sla.SilverAllocs < 0 || rep.AllocsPerOp <= sla.SilverAllocs

	if rep.NsPerOp > 0 && rep.NsPerOp <= sla.GoldNs && goldAllocsOK && structOK && slotOK {
		return TierGold
	}
	if rep.NsPerOp > 0 && rep.NsPerOp <= sla.SilverNs && silverAllocsOK {
		return TierSilver
	}
	if sla.BronzeNs <= 0 || rep.NsPerOp <= sla.BronzeNs {
		return TierBronze
	}
	// Functional pass but missed even Bronze latency budget -> still breached by alien speed!
	rep.Passed = false
	rep.FailReason = fmt.Sprintf("逻辑正确，但耗时 %.1f ns/op 超过防线底线（需 ≤ %.0f ns/op），外星舰队突破火力网！", rep.NsPerOp, sla.BronzeNs)
	return TierFail
}

func computeVisualTelemetry(rep *Report, sla SLA) {
	// GC STW risk rises rapidly with allocs/op and B/op
	if rep.AllocsPerOp == 0 && rep.BytesPerOp == 0 {
		rep.GCStwRisk = 0.02
	} else {
		risk := float32(rep.AllocsPerOp)*0.24 + float32(rep.BytesPerOp)/256.0
		if risk > 1 {
			risk = 1
		}
		rep.GCStwRisk = max(0.18, risk)
	}
	// L1 cache locality score reflects speed vs Gold budget + struct density
	if sla.GoldNs > 0 && rep.NsPerOp > 0 {
		ratio := float32(sla.GoldNs / rep.NsPerOp)
		if ratio > 1 {
			ratio = 1
		}
		if ratio < 0.12 {
			ratio = 0.12
		}
		rep.CacheHitEst = ratio
	} else {
		rep.CacheHitEst = 0.85
	}
	if rep.StructSize > 0 && rep.PaddingBytes > 0 {
		density := float32(rep.StructSize-rep.PaddingBytes) / float32(rep.StructSize)
		rep.CacheHitEst = min(rep.CacheHitEst, density)
	}
}

func cleanCompilerError(out string) string {
	var kept []string
	for _, raw := range strings.Split(strings.ReplaceAll(out, "\r", ""), "\n") {
		s := strings.TrimSpace(raw)
		if s == "" || strings.HasPrefix(s, "# ") || strings.HasPrefix(s, "FAIL") {
			continue
		}
		s = strings.TrimPrefix(s, ".\\")
		s = strings.TrimPrefix(s, "./")
		kept = append(kept, s)
		if len(kept) >= 4 {
			break
		}
	}
	if len(kept) == 0 {
		return "编译失败，请检查 Go 语法与函数签名。"
	}
	return strings.Join(kept, "\n")
}

func extractTestFailure(out string) string {
	for _, raw := range strings.Split(strings.ReplaceAll(out, "\r", ""), "\n") {
		s := strings.TrimSpace(raw)
		if strings.Contains(s, "defense_test.go:") {
			if idx := strings.Index(s, ": "); idx >= 0 {
				return strings.TrimSpace(s[idx+2:])
			}
		}
		if strings.Contains(s, "panic:") || strings.Contains(s, "fatal error:") {
			return s
		}
	}
	return "防线测试未通过，检查边界条件或并发安全。"
}
