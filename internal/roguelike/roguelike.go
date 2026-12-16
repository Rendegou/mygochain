// Package roguelike implements the Node Defense ("节点守卫战") roguelike run engine.
package roguelike

import (
	"arcchain/internal/curriculum"
	"arcchain/internal/govm"
	"fmt"
	"math/rand/v2"
	"strings"
)

type RelicID string

const (
	RelicShield    RelicID = "shield"
	RelicLens      RelicID = "lens"
	RelicOverclock RelicID = "overclock"
	RelicHeal      RelicID = "heal"
	RelicHintChip  RelicID = "hintchip"
	RelicCombo     RelicID = "combo"
)

type Relic struct {
	ID   RelicID
	Name string
	Tag  string
	Desc string
}

var AllRelics = []Relic{
	{RelicShield, "语法护盾", "防御", "抵挡下一次代码失误，免除扣除 1 颗节点生命 ♥"},
	{RelicLens, "数据透视镜", "情报", "显示每一波全部攻击样本参数，告别盲猜"},
	{RelicOverclock, "矿机超频", "收益", "后续每通过一波，晶石奖励提升 50%"},
	{RelicHeal, "节点热修复", "恢复", "立刻修复 1 颗受损节点生命 ♥（最高 3 颗）"},
	{RelicHintChip, "语法提示芯片", "辅助", "每波免费显示一条关键 Go 思路提示"},
	{RelicCombo, "连击算力核", "爆发", "连续一次通过波次时，每次额外奖励 +20 晶石"},
}

type TestCase struct {
	Label   string
	Summary string
	Globals map[string]govm.Value
	WantVar string
	WantVal govm.Value
}

type Wave struct {
	Number   int
	Title    string
	Threat   string
	Scene    curriculum.SceneKind
	Goal     string
	Starter  string
	Solution string
	Hint     string
	Chips    []curriculum.TokenChip
	Cases    []TestCase
	Reward   int
}

type RunState struct {
	Active       bool
	WaveIdx      int
	TotalWaves   int
	Lives        int
	MaxLives     int
	Shields      int
	Crystals     int
	Streak       int
	Overclock    bool
	HasLens      bool
	HasHintChip  bool
	ComboCore    bool
	Relics       []Relic
	Waves        []Wave
	Choosing     bool
	Offer        []Relic
	Won          bool
	Lost         bool
	Code         string
	LastResult   govm.Result
	LastCasePass []bool
	Feedback     string
}

func NewRun() *RunState {
	waves := generateWaves()
	return &RunState{
		Active:     true,
		WaveIdx:    0,
		TotalWaves: len(waves),
		Lives:      3,
		MaxLives:   3,
		Waves:      waves,
		Code:       waves[0].Starter,
	}
}

func (r *RunState) CurrentWave() Wave {
	if r.WaveIdx < 0 || r.WaveIdx >= len(r.Waves) {
		return Wave{}
	}
	return r.Waves[r.WaveIdx]
}

// Submit tests the learner's Go code against every randomized case in the current wave.
func (r *RunState) Submit(code string) (passed bool, msg string) {
	r.Code = code
	w := r.CurrentWave()
	r.LastCasePass = make([]bool, len(w.Cases))

	for i, tc := range w.Cases {
		res := govm.Run(code, govm.Options{
			MaxSteps: 600,
			Globals:  tc.Globals,
		})
		r.LastResult = res
		if res.Error != "" {
			msg = fmt.Sprintf("第 %d 行语法或运行出错：%s", res.ErrLine, res.Error)
			r.applyDamage(msg)
			return false, r.Feedback
		}
		got, ok := res.Vars[tc.WantVar]
		if !ok {
			msg = fmt.Sprintf("样本 #%d（%s）未算出变量 %s。", i+1, tc.Label, tc.WantVar)
			r.applyDamage(msg)
			return false, r.Feedback
		}
		if !got.Equal(tc.WantVal) {
			msg = fmt.Sprintf("样本 #%d（%s）防御失手：%s 算出了 %s，但应为 %s。",
				i+1, tc.Label, tc.WantVar, got.Inspect(), tc.WantVal.Inspect())
			r.applyDamage(msg)
			return false, r.Feedback
		}
		r.LastCasePass[i] = true
	}

	// Wave cleared!
	r.Streak++
	gain := w.Reward
	if r.Overclock {
		gain = gain * 3 / 2
	}
	if r.ComboCore && r.Streak >= 2 {
		gain += 20
	}
	r.Crystals += gain
	r.Feedback = fmt.Sprintf("成功守住第 %d 波！获得 +%d 晶石。", w.Number, gain)

	if r.WaveIdx+1 >= len(r.Waves) {
		r.Won = true
		return true, fmt.Sprintf("全波次守卫成功！共收获 %d 晶石，你的节点坚不可摧！", r.Crystals)
	}
	r.Choosing = true
	r.Offer = r.rollRelics()
	return true, r.Feedback
}

func (r *RunState) applyDamage(reason string) {
	r.Streak = 0
	if r.Shields > 0 {
		r.Shields--
		r.Feedback = "🛡 语法护盾触发，免除本次扣血！" + reason
		return
	}
	r.Lives--
	if r.Lives <= 0 {
		r.Lives = 0
		r.Lost = true
		r.Feedback = "节点生命耗尽，本次守卫结束。" + reason
		return
	}
	r.Feedback = fmt.Sprintf("节点受损 -1 ♥（剩余 %d 颗）。%s", r.Lives, reason)
}

func (r *RunState) PickRelic(idx int) {
	if !r.Choosing || idx < 0 || idx >= len(r.Offer) {
		return
	}
	rel := r.Offer[idx]
	r.Relics = append(r.Relics, rel)
	switch rel.ID {
	case RelicShield:
		r.Shields++
	case RelicLens:
		r.HasLens = true
	case RelicOverclock:
		r.Overclock = true
	case RelicHeal:
		if r.Lives < r.MaxLives {
			r.Lives++
		}
	case RelicHintChip:
		r.HasHintChip = true
	case RelicCombo:
		r.ComboCore = true
	}
	r.Choosing = false
	r.Offer = nil
	r.WaveIdx++
	r.LastCasePass = nil
	r.Feedback = ""
	r.Code = r.CurrentWave().Starter
}

func (r *RunState) rollRelics() []Relic {
	perm := rand.Perm(len(AllRelics))
	out := make([]Relic, 0, 3)
	for _, idx := range perm {
		rel := AllRelics[idx]
		if rel.ID == RelicHeal && r.Lives >= r.MaxLives {
			continue
		}
		if rel.ID == RelicLens && r.HasLens {
			continue
		}
		if rel.ID == RelicOverclock && r.Overclock {
			continue
		}
		if rel.ID == RelicHintChip && r.HasHintChip {
			continue
		}
		if rel.ID == RelicCombo && r.ComboCore {
			continue
		}
		out = append(out, rel)
		if len(out) == 3 {
			break
		}
	}
	for len(out) < 3 {
		out = append(out, AllRelics[0])
	}
	return out
}

func generateWaves() []Wave {
	// Wave 1: Randomized balance + fee gatekeeping
	fee1 := 1 + rand.IntN(3)
	balA := 15 + rand.IntN(20)
	amtOK := balA - fee1 - rand.IntN(5)
	amtOver := balA - fee1 + 2 + rand.IntN(6)

	w1 := Wave{
		Number:   1,
		Title:    "第 1 波 · 透支突袭",
		Threat:   fmt.Sprintf("一批转账涌入，每笔固定扣 %d 枚手续费。拦下负数与透支请求！", fee1),
		Scene:    curriculum.SceneConveyor,
		Goal:     fmt.Sprintf("已预置 balance 和 amount。算出布尔值 allow：amount > 0 且 amount + %d <= balance。", fee1),
		Starter:  fmt.Sprintf("// balance 和 amount 由每组测试自动注入\nallow := amount > 0"),
		Solution: fmt.Sprintf("allow := amount > 0 && amount + %d <= balance", fee1),
		Hint:     fmt.Sprintf("把手续费 %d 也算进支出：amount > 0 && amount + %d <= balance。", fee1, fee1),
		Chips: []curriculum.TokenChip{
			{Code: "&&", Tip: "并且"},
			{Code: fmt.Sprintf("amount + %d <= balance", fee1), Tip: "含手续费不超余额"},
		},
		Reward: 30,
		Cases: []TestCase{
			{
				Label: "正常转账", Summary: fmt.Sprintf("balance=%d, amount=%d", balA, amtOK),
				Globals: map[string]govm.Value{"balance": govm.IntVal(balA), "amount": govm.IntVal(amtOK)},
				WantVar: "allow", WantVal: govm.BoolVal(true),
			},
			{
				Label: "超额透支", Summary: fmt.Sprintf("balance=%d, amount=%d", balA, amtOver),
				Globals: map[string]govm.Value{"balance": govm.IntVal(balA), "amount": govm.IntVal(amtOver)},
				WantVar: "allow", WantVal: govm.BoolVal(false),
			},
			{
				Label: "负数攻击", Summary: fmt.Sprintf("balance=%d, amount=-3", balA),
				Globals: map[string]govm.Value{"balance": govm.IntVal(balA), "amount": govm.IntVal(-3)},
				WantVar: "allow", WantVal: govm.BoolVal(false),
			},
		},
	}

	// Wave 2: Batch transaction filter & sum
	minTx := 5 + rand.IntN(5)
	s1 := []int{minTx + 4, minTx - 2, minTx + 10, 0, minTx}
	s2 := []int{minTx - 1, minTx + 7, minTx + 2, -4}
	sumAbove := func(xs []int) int {
		tot := 0
		for _, x := range xs {
			if x >= minTx {
				tot += x
			}
		}
		return tot
	}
	w2 := Wave{
		Number:   2,
		Title:    "第 2 波 · 垃圾粉尘过滤",
		Threat:   fmt.Sprintf("攻击者混入了小于 %d 枚的粉尘垃圾交易。只统计 >= %d 的合法总额！", minTx, minTx),
		Scene:    curriculum.SceneStorage,
		Goal:     fmt.Sprintf("遍历已注入的切片 txs，把所有 >= %d 的金额累加进 total。", minTx),
		Starter:  "total := 0\nfor _, v := range txs {\n  // 只累加达标金额\n  \n}",
		Solution: fmt.Sprintf("total := 0\nfor _, v := range txs {\n  if v >= %d {\n    total += v\n  }\n}", minTx),
		Hint:     fmt.Sprintf("在循环里加判断：if v >= %d { total += v }。", minTx),
		Chips: []curriculum.TokenChip{
			{Code: fmt.Sprintf("if v >= %d {", minTx), Tip: "过滤掉粉尘交易"},
			{Code: "total += v", Tip: "累加到 total"},
		},
		Reward: 40,
		Cases: []TestCase{
			{
				Label: "混合批次 A", Summary: fmt.Sprintf("txs=%v", s1),
				Globals: map[string]govm.Value{"txs": govm.IntSliceVal(s1...)},
				WantVar: "total", WantVal: govm.IntVal(sumAbove(s1)),
			},
			{
				Label: "混合批次 B", Summary: fmt.Sprintf("txs=%v", s2),
				Globals: map[string]govm.Value{"txs": govm.IntSliceVal(s2...)},
				WantVar: "total", WantVal: govm.IntVal(sumAbove(s2)),
			},
		},
	}

	// Wave 3: UTXO conservation audit
	inA := 30 + rand.IntN(20)
	w3 := Wave{
		Number:   3,
		Title:    "第 3 波 · 凭空造币警报",
		Threat:   "有人试图构造输出大于输入的假交易来偷印金币。算清输出总和并拦截！",
		Scene:    curriculum.SceneVault,
		Goal:     "遍历 outs 求和，算出 valid：输出总和 <= input 且每笔输出都 > 0。",
		Starter:  "sum := 0\nvalid := true\nfor _, x := range outs {\n  // 检查负输出并累加 sum\n  sum += x\n}\n// 最后还要检查 sum <= input\n",
		Solution: "sum := 0\nvalid := true\nfor _, x := range outs {\n  if x <= 0 {\n    valid = false\n  }\n  sum += x\n}\nif sum > input {\n  valid = false\n}",
		Hint:     "循环里遇到 x <= 0 就把 valid = false；循环结束后如果 sum > input 也把 valid = false。",
		Chips: []curriculum.TokenChip{
			{Code: "if x <= 0 { valid = false }", Tip: "禁止负数或零输出"},
			{Code: "if sum > input { valid = false }", Tip: "禁止输出超过输入"},
		},
		Reward: 50,
		Cases: []TestCase{
			{
				Label: "合法找零", Summary: fmt.Sprintf("input=%d, outs=[10, %d]", inA, inA-12),
				Globals: map[string]govm.Value{"input": govm.IntVal(inA), "outs": govm.IntSliceVal(10, inA-12)},
				WantVar: "valid", WantVal: govm.BoolVal(true),
			},
			{
				Label: "凭空增发", Summary: fmt.Sprintf("input=%d, outs=[%d, 5]", inA, inA),
				Globals: map[string]govm.Value{"input": govm.IntVal(inA), "outs": govm.IntSliceVal(inA, 5)},
				WantVar: "valid", WantVal: govm.BoolVal(false),
			},
			{
				Label: "负数绕过", Summary: fmt.Sprintf("input=%d, outs=[%d, -10]", inA, inA+5),
				Globals: map[string]govm.Value{"input": govm.IntVal(inA), "outs": govm.IntSliceVal(inA+5, -10)},
				WantVar: "valid", WantVal: govm.BoolVal(false),
			},
		},
	}

	// Wave 4: Hash tamper detection
	badIdx1 := 1 + rand.IntN(2)
	origData := []string{"Genesis", "A->B:9", "B->C:4", "C->D:2"}
	origHashes := make([]string, len(origData))
	for i, d := range origData {
		origHashes[i] = govm.ShortSHA256(d)
	}
	tampered := append([]string(nil), origData...)
	tampered[badIdx1] = "HACKED!"

	w4 := Wave{
		Number:   4,
		Title:    "第 4 波 · 历史账本巡检",
		Threat:   "暗网黑客偷偷改写了一块旧账。写出巡检循环，精准找出坏块下标（没坏块返回 -1）。",
		Scene:    curriculum.SceneChain,
		Goal:     "对比 sha256Hex(data[i]) 与 saved[i]，把第一个不匹配的下标存进 bad（全正常保持 -1）。",
		Starter:  "bad := -1\nfor i := 0; i < len(data); i++ {\n  // 核对每块指纹\n  \n}",
		Solution: "bad := -1\nfor i := 0; i < len(data); i++ {\n  if sha256Hex(data[i]) != saved[i] {\n    bad = i\n    break\n  }\n}",
		Hint:     "用 if sha256Hex(data[i]) != saved[i] { bad = i; break }。",
		Chips: []curriculum.TokenChip{
			{Code: "if sha256Hex(data[i]) != saved[i] {", Tip: "发现指纹不匹配"},
			{Code: "bad = i", Tip: "记录坏块下标"},
			{Code: "break", Tip: "立即停下"},
		},
		Reward: 60,
		Cases: []TestCase{
			{
				Label: "篡改链", Summary: fmt.Sprintf("第 %d 块被暗改", badIdx1),
				Globals: map[string]govm.Value{"data": govm.StringSliceVal(tampered...), "saved": govm.StringSliceVal(origHashes...)},
				WantVar: "bad", WantVal: govm.IntVal(badIdx1),
			},
			{
				Label: "完好链", Summary: "全部区块完好",
				Globals: map[string]govm.Value{"data": govm.StringSliceVal(origData...), "saved": govm.StringSliceVal(origHashes...)},
				WantVar: "bad", WantVal: govm.IntVal(-1),
			},
		},
	}

	// Wave 5: Signature & double-spend ambush
	priv := fmt.Sprintf("wallet-%d", 100+rand.IntN(900))
	pub := govm.DerivePubKey(priv)
	goodMsg := fmt.Sprintf("A->B:%d", 5+rand.IntN(9))
	goodSig := govm.SignMessage(priv, goodMsg)

	w5 := Wave{
		Number:   5,
		Title:    "第 5 波 · 双花与伪造签名突袭",
		Threat:   "黑客同时发动「伪造改金额」与「重放旧钞票」双重袭击！",
		Scene:    curriculum.SceneVault,
		Goal:     "同时验证 verify(pub, msg, sig) 为真，且凭证 id 仍在 utxo 里（_, ok := utxo[id]），算出 accept。",
		Starter:  "_, ok := utxo[id]\n// 结合 verify(pub, msg, sig) 与 ok 算出 accept\naccept := false",
		Solution: "_, ok := utxo[id]\naccept := verify(pub, msg, sig) && ok",
		Hint:     "写成 accept := verify(pub, msg, sig) && ok。",
		Chips: []curriculum.TokenChip{
			{Code: "verify(pub, msg, sig) && ok", Tip: "签名真且钞票未花掉"},
		},
		Reward: 70,
		Cases: []TestCase{
			{
				Label: "合法支付", Summary: "真签名 + 未消费凭证 u1",
				Globals: map[string]govm.Value{
					"pub": govm.StringVal(pub), "msg": govm.StringVal(goodMsg), "sig": govm.StringVal(goodSig),
					"id": govm.StringVal("u1"), "utxo": govm.StringIntMapVal(map[string]int{"u1": 20}),
				},
				WantVar: "accept", WantVal: govm.BoolVal(true),
			},
			{
				Label: "改金额伪造", Summary: "消息被改成 A->Eve:99",
				Globals: map[string]govm.Value{
					"pub": govm.StringVal(pub), "msg": govm.StringVal("A->Eve:99"), "sig": govm.StringVal(goodSig),
					"id": govm.StringVal("u1"), "utxo": govm.StringIntMapVal(map[string]int{"u1": 20}),
				},
				WantVar: "accept", WantVal: govm.BoolVal(false),
			},
			{
				Label: "旧钞双花", Summary: "真签名但 u1 已被删除",
				Globals: map[string]govm.Value{
					"pub": govm.StringVal(pub), "msg": govm.StringVal(goodMsg), "sig": govm.StringVal(goodSig),
					"id": govm.StringVal("u1"), "utxo": govm.StringIntMapVal(map[string]int{"u2": 8}),
				},
				WantVar: "accept", WantVal: govm.BoolVal(false),
			},
		},
	}

	// Wave 6 Boss: Fork & Consensus Arbiter
	w6 := Wave{
		Number:   6,
		Title:    "第 6 波 Boss · 恶意分叉总攻",
		Threat:   "51% 算力恶意分叉来袭！在分支 A 和 B 之间选出合法且工作量最大的主链（都无效选 \"NONE\"）。",
		Scene:    curriculum.SceneMining,
		Goal:     "根据 validA/workA 与 validB/workB，把最终获胜链名存入 winner（\"A\"、\"B\" 或 \"NONE\"）。",
		Starter:  "winner := \"NONE\"\n// 只考虑合法分支，两者都合法时选工作量更大的\n",
		Solution: "winner := \"NONE\"\nif validA && (!validB || workA >= workB) {\n  winner = \"A\"\n} else if validB {\n  winner = \"B\"\n}",
		Hint:     "先判 A：if validA && (!validB || workA >= workB) { winner = \"A\" }，否则若 validB 就选 \"B\"。",
		Chips: []curriculum.TokenChip{
			{Code: `if validA && (!validB || workA >= workB) {`, Tip: "A 合法且 B 无效或 A 算力不小于 B"},
			{Code: `winner = "A"`, Tip: "选择分支 A"},
			{Code: `} else if validB { winner = "B" }`, Tip: "否则若 B 合法则选 B"},
		},
		Reward: 100,
		Cases: []TestCase{
			{
				Label: "恶意高算力 B", Summary: "A有效(10) vs B无效(25)",
				Globals: map[string]govm.Value{
					"validA": govm.BoolVal(true), "workA": govm.IntVal(10),
					"validB": govm.BoolVal(false), "workB": govm.IntVal(25),
				},
				WantVar: "winner", WantVal: govm.StringVal("A"),
			},
			{
				Label: "正常分叉竞争", Summary: "A有效(10) vs B有效(14)",
				Globals: map[string]govm.Value{
					"validA": govm.BoolVal(true), "workA": govm.IntVal(10),
					"validB": govm.BoolVal(true), "workB": govm.IntVal(14),
				},
				WantVar: "winner", WantVal: govm.StringVal("B"),
			},
			{
				Label: "双假链拦截", Summary: "A无效(8) vs B无效(12)",
				Globals: map[string]govm.Value{
					"validA": govm.BoolVal(false), "workA": govm.IntVal(8),
					"validB": govm.BoolVal(false), "workB": govm.IntVal(12),
				},
				WantVar: "winner", WantVal: govm.StringVal("NONE"),
			},
		},
	}

	return []Wave{w1, w2, w3, w4, w5, w6}
}

// Helper for summarizing wave progress neatly.
func (r *RunState) RelicNames() string {
	if len(r.Relics) == 0 {
		return "暂无强化"
	}
	names := make([]string, len(r.Relics))
	for i, rel := range r.Relics {
		names[i] = rel.Name
	}
	return strings.Join(names, " · ")
}
