// Package curriculum defines the 28-level Go & Blockchain progression, interactive toys,
// evaluation logic, and JSON custom pack loading.
package curriculum

import (
	"arcchain/internal/govm"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type SceneKind string

const (
	SceneCrates   SceneKind = "crates"   // Variables & expressions workshop
	SceneConveyor SceneKind = "conveyor" // Conditionals & loop conveyor belt
	SceneStorage  SceneKind = "storage"  // Slices, maps, functions & structs
	SceneChain    SceneKind = "chain"    // SHA-256 & tamper-evident block chain
	SceneMerkle   SceneKind = "merkle"   // 3D Merkle verification tree
	SceneVault    SceneKind = "vault"    // UTXO wallet & digital signature gate
	SceneMining   SceneKind = "mining"   // Proof-of-work rig, forks & full node
)

// TokenChip is a click-to-insert Go syntax chip with a plain-Chinese beginner explanation.
type TokenChip struct {
	Code string `json:"code"`
	Tip  string `json:"tip"`
}

// ToyPreset lets beginners poke a 3D phenomenon interactively before coding.
type ToyPreset struct {
	Label   string `json:"label"`
	Detail  string `json:"detail"`
	Payload string `json:"payload"`
}

// Level defines one handcrafted, self-contained teaching stage.
type Level struct {
	ID          string
	Number      int
	ChapterIdx  int
	ChapterName string
	Title       string
	Goal        string // 1-sentence clear objective
	Concept     string // plain-Chinese intuition before coding
	Scene       SceneKind
	Starter     string      // initial editable Go code with clear guidance
	Solution    string      // verified clean Go reference solution
	Chips       []TokenChip // clickable real-Go syntax chips (no A/B/C guessing)
	Hints       [2]string   // Stage 1 intuition hint, Stage 2 syntax hint (Stage 3 = Solution)
	Takeaway    string      // concise post-clear insight
	Toys        []ToyPreset // optional pre-coding interactive toys

	// Setup builds initial VM globals, struct defs, and injected scene builtins.
	Setup func() govm.Options
	// Verify checks the execution outcome (NOT string equality!) and returns (passed, diagnosis).
	Verify func(res govm.Result) (bool, string)
}

// Chapter groups levels into a thematic 3D voxel island.
type Chapter struct {
	Index    int
	Name     string
	Subtitle string
	Scene    SceneKind
	Building string // structure unlocked on the player's persistent node island
}

var Chapters = []Chapter{
	{0, "01 变量工坊", "输出、运算与储物箱", SceneCrates, "变量工坊"},
	{1, "02 守门传送带", "条件判断与循环流水线", SceneConveyor, "安检闸门"},
	{2, "03 账本与机器", "切片、映射、函数与结构", SceneStorage, "账本大厅"},
	{3, "04 哈希防篡改", "SHA-256 与区块锁链", SceneChain, "哈希熔炉"},
	{4, "05 钱包与签名", "默克尔树、UTXO 与验签", SceneVault, "签名金库"},
	{5, "06 矿机与节点", "工作量、分叉与全节点", SceneMining, "矿机算力塔"},
}

// Eval runs a level's code inside govm and validates the outcome.
func (l Level) Eval(code string) (govm.Result, bool, string) {
	opts := govm.Options{MaxSteps: 800}
	if l.Setup != nil {
		opts = l.Setup()
		if opts.MaxSteps <= 0 {
			opts.MaxSteps = 800
		}
	}
	res := govm.Run(code, opts)
	if res.Error != "" {
		return res, false, fmt.Sprintf("第 %d 行：%s", res.ErrLine, res.Error)
	}
	if l.Verify == nil {
		return res, true, l.Takeaway
	}
	ok, msg := l.Verify(res)
	if ok {
		if msg == "" {
			msg = l.Takeaway
		}
		return res, true, msg
	}
	return res, false, msg
}

// CustomPackLevel enables users or AI to add extra levels via JSON files in packs/*.json.
type CustomPackLevel struct {
	Chapter    string            `json:"chapter"`
	Title      string            `json:"title"`
	Goal       string            `json:"goal"`
	Concept    string            `json:"concept"`
	Scene      SceneKind         `json:"scene"`
	Starter    string            `json:"starter"`
	Solution   string            `json:"solution"`
	Chips      []TokenChip       `json:"chips"`
	Hints      [2]string         `json:"hints"`
	Takeaway   string            `json:"takeaway"`
	ExpectOut  string            `json:"expect_output"`
	ExpectVars map[string]string `json:"expect_vars"`
}

// LoadCustomPacks scans a directory for UTF-8 JSON packs and turns them into playable Levels.
func LoadCustomPacks(dir string, startNum int) []Level {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []Level
	num := startNum
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".json") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil || len(b) > 1<<20 {
			continue
		}
		var raw []CustomPackLevel
		if err := json.Unmarshal(b, &raw); err != nil {
			continue
		}
		for i, item := range raw {
			if strings.TrimSpace(item.Title) == "" || strings.TrimSpace(item.Solution) == "" {
				continue
			}
			sc := item.Scene
			if sc == "" {
				sc = SceneCrates
			}
			chName := item.Chapter
			if chName == "" {
				chName = "扩展课程"
			}
			expectOut := strings.TrimSpace(item.ExpectOut)
			expectVars := item.ExpectVars
			takeaway := item.Takeaway
			out = append(out, Level{
				ID:          fmt.Sprintf("pack/%s/%d", entry.Name(), i),
				Number:      num,
				ChapterIdx:  len(Chapters),
				ChapterName: chName,
				Title:       item.Title,
				Goal:        item.Goal,
				Concept:     item.Concept,
				Scene:       sc,
				Starter:     item.Starter,
				Solution:    item.Solution,
				Chips:       item.Chips,
				Hints:       item.Hints,
				Takeaway:    takeaway,
				Verify: func(res govm.Result) (bool, string) {
					if expectOut != "" {
						got := strings.TrimSpace(strings.Join(res.Outputs, "\n"))
						if got != expectOut {
							return false, fmt.Sprintf("当前输出是「%s」，目标输出是「%s」。", got, expectOut)
						}
					}
					for k, want := range expectVars {
						v, ok := res.Vars[k]
						if !ok {
							return false, fmt.Sprintf("还没创建变量 %s。", k)
						}
						if v.Display() != want {
							return false, fmt.Sprintf("变量 %s 当前是 %s，目标应为 %s。", k, v.Display(), want)
						}
					}
					return true, takeaway
				},
			})
			num++
		}
	}
	return out
}
