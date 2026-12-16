package main

import (
	"arcchain/internal/bench"
	"arcchain/internal/invasion"
	"fmt"
	"math"
	"math/rand/v2"

	"github.com/egoist/mygo/ui"
)

type TurretKind int

const (
	TurretEmpty TurretKind = iota
	TurretSentinel
	TurretPool
	TurretCache
	TurretBloom
	TurretShards
	TurretPrism
)

type TurretSpec struct {
	Kind       TurretKind
	Name       string
	Tech       string
	Counter    string
	Cost       int
	Color      ui.Color
	Icon       *ui.SVG
	KernelWave int // index into invasion.AllWaves() (0..7)
	Tune1Name  string
	Tune1Off   string
	Tune1On    string
	Tune1Cost  int
	BaseDPS    float64
	BaseCD     float64
	BaseAlloc  float64 // heap % added per shot when unoptimized
}

var TurretCatalog = []TurretSpec{
	{
		Kind: TurretSentinel, Name: "Sentinel 令牌桶炮", Tech: "Token Bucket / CAS", Counter: "克制: DDoS 蝗虫群",
		Cost: 80, Color: ui.Hex("#38bdf8"), Icon: icoShield, KernelWave: 4,
		Tune1Name: "限流并发模式", Tune1Off: "全局 Mutex 锁", Tune1On: "无锁 GCRA CAS", Tune1Cost: 55,
		BaseDPS: 26, BaseCD: 0.42, BaseAlloc: 1.5,
	},
	{
		Kind: TurretPool, Name: "sync.Pool 回收炮", Tech: "Zero-Alloc Arena", Counter: "克制: 堆分配轰炸 & 清 GC",
		Cost: 90, Color: colEmerald, Icon: icoPool, KernelWave: 3,
		Tune1Name: "缓冲分配策略", Tune1Off: "每次 make 堆分配", Tune1On: "sync.Pool *[]byte 复用", Tune1Cost: 60,
		BaseDPS: 34, BaseCD: 0.55, BaseAlloc: 5.5,
	},
	{
		Kind: TurretCache, Name: "L1 防伪共享炮", Tech: "64B Padding + Align", Counter: "克制: 伪共享震荡舰",
		Cost: 100, Color: colAmber, Icon: icoCache, KernelWave: 1,
		Tune1Name: "缓存行隔离", Tune1Off: "8B 挤同线 (MESI抖动)", Tune1On: "64B [56]byte 填充", Tune1Cost: 65,
		BaseDPS: 38, BaseCD: 0.52, BaseAlloc: 1.2,
	},
	{
		Kind: TurretBloom, Name: "Redis 布隆拦截网", Tech: "8KB L1d Bitset", Counter: "克制: 缓存穿透幽灵",
		Cost: 110, Color: colViolet, Icon: icoBloom, KernelWave: 5,
		Tune1Name: "过滤器结构", Tune1Off: "大 Map (147KB 溢出)", Tune1On: "8KB L1d 位图 [1024]u64", Tune1Cost: 70,
		BaseDPS: 36, BaseCD: 0.46, BaseAlloc: 3.2,
	},
	{
		Kind: TurretShards, Name: "BigCache 分片炮", Tech: "64-Shard RWMutex", Counter: "克制: 死锁重甲巨兽",
		Cost: 130, Color: ui.Hex("#60a5fa"), Icon: icoShards, KernelWave: 6,
		Tune1Name: "锁分片粒度", Tune1Off: "单把全局 Mutex", Tune1On: "64 分片并行 RWMutex", Tune1Cost: 85,
		BaseDPS: 48, BaseCD: 0.62, BaseAlloc: 1.5,
	},
	{
		Kind: TurretPrism, Name: "Singleflight 棱镜", Tech: "Coalesce + Ring", Counter: "克制: 惊群死星 Boss",
		Cost: 150, Color: ui.Hex("#f472b6"), Icon: icoPrism, KernelWave: 7,
		Tune1Name: "惊群归并内核", Tune1Off: "直连透传 + 切片搬移", Tune1On: "WaitGroup归并 + Ring&1023", Tune1Cost: 95,
		BaseDPS: 64, BaseCD: 0.68, BaseAlloc: 2.5,
	},
}

func specOf(k TurretKind) TurretSpec {
	for _, sp := range TurretCatalog {
		if sp.Kind == k {
			return sp
		}
	}
	return TurretCatalog[0]
}

// Interactive Struct Field Alignment Puzzle (embedded inside L1 Cache Turret!)
type StructFieldItem struct {
	Name string
	Type string
	Size int
}

var alienStructFields = [5]StructFieldItem{
	{Name: "Active", Type: "bool", Size: 1},
	{Name: "HP", Type: "int64", Size: 8},
	{Name: "Shield", Type: "bool", Size: 1},
	{Name: "Armor", Type: "int64", Size: 8},
	{Name: "Tag", Type: "byte", Size: 1},
}

// ComputeStructLayout computes exact Go 64-bit alignment byte offsets & total sizeof for any field order!
func ComputeStructLayout(order [5]int) (spans []bench.FieldSpan, total, padding int) {
	off := 0
	maxAlign := 1
	used := 0
	for _, idx := range order {
		if idx < 0 || idx >= len(alienStructFields) {
			continue
		}
		f := alienStructFields[idx]
		if f.Size > maxAlign {
			maxAlign = f.Size
		}
		if rem := off % f.Size; rem != 0 {
			off += f.Size - rem
		}
		spans = append(spans, bench.FieldSpan{Name: f.Name, Type: f.Type, Offset: off, Size: f.Size})
		off += f.Size
		used += f.Size
	}
	if rem := off % maxAlign; rem != 0 {
		off += maxAlign - rem
	}
	return spans, off, off - used
}

type TurretSlot struct {
	Index       int
	Kind        TurretKind
	Tune1       bool   // hardware architecture optimization switch unlocked & active!
	StructOrder [5]int // interactive field alignment order (default [0,1,2,3,4] = 40B; optimal = 24B!)
	FireTimer   float64
	Recoil      float64
	Kills       int
	Jammed      bool // true if affected by False-Sharing Disruptor while unpadded
}

func (ts *TurretSlot) StructAligned24B() bool {
	if ts.Kind != TurretCache {
		return false
	}
	_, sz, _ := ComputeStructLayout(ts.StructOrder)
	return sz <= 24
}

func (ts *TurretSlot) Level(goldMap map[TurretKind]bool) int {
	if ts.Kind == TurretEmpty {
		return 0
	}
	lv := 1
	if ts.Tune1 || ts.StructAligned24B() {
		lv = 2
	}
	if goldMap[ts.Kind] {
		lv = 3
	}
	return lv
}

type EnemyKind int

const (
	EnemyDDoS EnemyKind = iota
	EnemyBomber
	EnemyGhost
	EnemyDisruptor
	EnemyJuggernaut
	EnemyBoss
)

func (e EnemyKind) Name() string {
	switch e {
	case EnemyDDoS:
		return "DDoS 蝗虫"
	case EnemyBomber:
		return "堆分配轰炸机"
	case EnemyGhost:
		return "缓存穿透幽灵"
	case EnemyDisruptor:
		return "伪共享震荡舰"
	case EnemyJuggernaut:
		return "死锁重甲巨兽"
	case EnemyBoss:
		return "惊群死星 Boss"
	default:
		return "未知入侵体"
	}
}

type Enemy struct {
	ID        int
	Kind      EnemyKind
	Angle     float64 // orbital approach angle in radians
	Elevation float64 // slight 3D height offset
	Dist      float64 // distance from planet center (spawns ~12.8 -> core hit at 5.7)
	Speed     float64
	HP, MaxHP float64
	Damage    float64
	Reward    int
	ScreenPos pt2 // updated each render frame for direct click-to-zap hit testing!
	HitRadius float32
	HitFlash  float64
	Priority  bool
}

type BeamFX struct {
	From, To  pt2
	Color     ui.Color
	TTL, Max  float64
	Overdrive bool
}

type ExplosionFX struct {
	Pos      pt2
	Color    ui.Color
	TTL, Max float64
	Scale    float32
}

type FloatText struct {
	Pos      pt2
	Text     string
	Color    ui.Color
	TTL, Max float64
}

type WavePlan struct {
	Number   int
	Title    string
	Threat   string
	Spawns   []EnemyKind
	Interval float64
}

var WavePlans = []WavePlan{
	{1, "W1 · DDoS 初次试探", "大量 DDoS 蝗虫与堆分配轰炸机逼近", []EnemyKind{EnemyDDoS, EnemyDDoS, EnemyDDoS, EnemyBomber, EnemyDDoS, EnemyBomber, EnemyDDoS, EnemyDDoS}, 1.35},
	{2, "W2 · 内存垃圾轰炸", "重型堆分配轰炸机试图撑爆 Heap 触发 GC STW", []EnemyKind{EnemyBomber, EnemyDDoS, EnemyBomber, EnemyBomber, EnemyDDoS, EnemyBomber, EnemyDDoS, EnemyBomber, EnemyBomber}, 1.25},
	{3, "W3 · 缓存穿透幽灵潮", "高闪避穿透幽灵无视普通炮火，需 Redis 布隆网", []EnemyKind{EnemyGhost, EnemyDDoS, EnemyGhost, EnemyGhost, EnemyBomber, EnemyGhost, EnemyGhost, EnemyDDoS, EnemyGhost}, 1.18},
	{4, "W4 · 伪共享震荡突袭", "MESI 震荡舰压制未做 64B 填充的相邻炮台", []EnemyKind{EnemyDisruptor, EnemyDDoS, EnemyDisruptor, EnemyBomber, EnemyGhost, EnemyDisruptor, EnemyDDoS, EnemyDisruptor, EnemyBomber}, 1.15},
	{5, "W5 · 死锁重甲强攻", "重甲巨兽拖慢单锁炮台，需 64 分片并发炮", []EnemyKind{EnemyJuggernaut, EnemyDDoS, EnemyDDoS, EnemyJuggernaut, EnemyBomber, EnemyGhost, EnemyJuggernaut, EnemyDisruptor, EnemyDDoS}, 1.20},
	{6, "W6 · 多维混合洪峰", "全频段外星舰队协同突击，考验整体架构调优", []EnemyKind{EnemyDDoS, EnemyGhost, EnemyBomber, EnemyDisruptor, EnemyJuggernaut, EnemyGhost, EnemyBomber, EnemyDDoS, EnemyJuggernaut, EnemyDisruptor, EnemyBomber}, 1.02},
	{7, "W7 · 高压超载突袭", "极速集群冲锋，需零分配与 L1 对齐防止崩盘", []EnemyKind{EnemyBomber, EnemyGhost, EnemyDisruptor, EnemyDDoS, EnemyJuggernaut, EnemyGhost, EnemyBomber, EnemyDisruptor, EnemyJuggernaut, EnemyDDoS, EnemyGhost, EnemyJuggernaut}, 0.92},
	{8, "W8 · 惊群死星前哨", "惊群 Boss 率重甲护卫压境，Singleflight 棱镜登场", []EnemyKind{EnemyJuggernaut, EnemyGhost, EnemyBoss, EnemyDDoS, EnemyBomber, EnemyDisruptor, EnemyGhost, EnemyJuggernaut}, 1.10},
	{9, "W9 · 核爆级并发风暴", "极限密度五兵种联攻，推荐烧录 Go 内核超频！", []EnemyKind{EnemyDisruptor, EnemyBomber, EnemyJuggernaut, EnemyGhost, EnemyDDoS, EnemyBomber, EnemyJuggernaut, EnemyGhost, EnemyDisruptor, EnemyBomber, EnemyJuggernaut, EnemyGhost, EnemyDDoS}, 0.82},
	{10, "W10 FINAL · 终极惊群死星舰队", "双死星母舰携全编队决战计算机星球！", []EnemyKind{EnemyJuggernaut, EnemyBoss, EnemyDisruptor, EnemyGhost, EnemyBomber, EnemyDDoS, EnemyJuggernaut, EnemyBoss, EnemyGhost, EnemyBomber, EnemyDisruptor}, 0.95},
}

type SimWorld struct {
	WaveNum    int // 1..10
	WaveActive bool
	Paused     bool
	SpeedMult  float64 // 1.0 or 2.0
	Victory    bool
	GameOver   bool

	CoreHP     float64
	MaxCoreHP  float64
	Credits    int
	TotalKills int

	// Live Computer Architecture Metrics (0..100)
	HeapUsage      float64 // hits 100 -> triggers GC STW Freeze!
	GCFreezeTimer  float64 // >0 means planet turrets frozen by STW!
	L1HitRate      float64
	LockContention float64

	// 3 Active Player Cooldown Abilities
	GCDCooldown   float64
	L1BoostCD     float64
	L1BoostActive float64
	ShieldCD      float64
	ShieldActive  float64
	ManualZapCD   float64

	// 6 Clickable Orbital Hardpoint Slots
	Slots         [6]TurretSlot
	SlotScreenPos [6]pt2
	SelectedSlot  int // 0..5, -1 = none
	BuiltCount    int
	KernelGold    map[TurretKind]bool
	KernelBestNs  map[TurretKind]float64

	// Active Combat Entities & VFX
	Enemies        []*Enemy
	SpawnQueue     []EnemyKind
	SpawnTimer     float64
	NextEnemyID    int
	Beams          []BeamFX
	Explosions     []ExplosionFX
	Popups         []FloatText
	ScreenShake    float64
	GopherPt       pt2
	StatusFlash    string
	StatusFlashTTL float64
}

func NewSimWorld() *SimWorld {
	sw := &SimWorld{
		WaveNum:      1,
		SpeedMult:    1.0,
		CoreHP:       100,
		MaxCoreHP:    100,
		Credits:      180,
		L1HitRate:    72,
		SelectedSlot: 1, // Highlight empty Slot 2 so player immediately sees how to build!
		KernelGold:   map[TurretKind]bool{},
		KernelBestNs: map[TurretKind]float64{},
	}
	for i := range sw.Slots {
		sw.Slots[i] = TurretSlot{
			Index:       i,
			StructOrder: [5]int{0, 1, 2, 3, 4}, // Unaligned 40B default!
		}
	}
	// Pre-install 1 Sentinel on Slot 1 so the planet already has an example turret
	sw.Slots[0].Kind = TurretSentinel
	return sw
}

func (sw *SimWorld) StartWave() {
	if sw.WaveActive || sw.GameOver || sw.Victory {
		return
	}
	plan := WavePlans[min(sw.WaveNum-1, len(WavePlans)-1)]
	sw.SpawnQueue = append([]EnemyKind(nil), plan.Spawns...)
	sw.SpawnTimer = 0.25
	sw.WaveActive = true
	sw.Paused = false
	sw.flash(plan.Title + " · 入侵警报！")
}

func (sw *SimWorld) flash(msg string) {
	sw.StatusFlash = msg
	sw.StatusFlashTTL = 2.6
}

func (sw *SimWorld) BuildTurret(slotIdx int, kind TurretKind) bool {
	if slotIdx < 0 || slotIdx >= len(sw.Slots) || sw.Slots[slotIdx].Kind != TurretEmpty {
		return false
	}
	sp := specOf(kind)
	if sw.Credits < sp.Cost {
		sw.flash(fmt.Sprintf("算力不足（需要 %d）", sp.Cost))
		return false
	}
	sw.Credits -= sp.Cost
	sw.BuiltCount++
	sw.Slots[slotIdx] = TurretSlot{
		Index:       slotIdx,
		Kind:        kind,
		StructOrder: [5]int{0, 1, 2, 3, 4},
	}
	sw.flash("已部署 " + sp.Name)
	return true
}

func (sw *SimWorld) SellTurret(slotIdx int) {
	if slotIdx < 0 || slotIdx >= len(sw.Slots) || sw.Slots[slotIdx].Kind == TurretEmpty {
		return
	}
	sp := specOf(sw.Slots[slotIdx].Kind)
	refund := sp.Cost * 7 / 10
	if sw.Slots[slotIdx].Tune1 {
		refund += sp.Tune1Cost * 7 / 10
	}
	sw.Credits += refund
	sw.Slots[slotIdx] = TurretSlot{Index: slotIdx, StructOrder: [5]int{0, 1, 2, 3, 4}}
	sw.flash(fmt.Sprintf("已拆除回收 +%d 算力", refund))
}

func (sw *SimWorld) BuyTune1(slotIdx int) bool {
	if slotIdx < 0 || slotIdx >= len(sw.Slots) {
		return false
	}
	ts := &sw.Slots[slotIdx]
	if ts.Kind == TurretEmpty || ts.Tune1 {
		return false
	}
	sp := specOf(ts.Kind)
	if sw.Credits < sp.Tune1Cost {
		sw.flash(fmt.Sprintf("算力不足（需 %d 升级）", sp.Tune1Cost))
		return false
	}
	sw.Credits -= sp.Tune1Cost
	ts.Tune1 = true
	sw.flash("硬件调优生效：" + sp.Tune1On)
	return true
}

func (sw *SimWorld) SwapStructField(slotIdx, posA, posB int) {
	if slotIdx < 0 || slotIdx >= len(sw.Slots) || posA < 0 || posA >= 5 || posB < 0 || posB >= 5 {
		return
	}
	ts := &sw.Slots[slotIdx]
	ts.StructOrder[posA], ts.StructOrder[posB] = ts.StructOrder[posB], ts.StructOrder[posA]
	_, sz, pad := ComputeStructLayout(ts.StructOrder)
	if sz <= 24 {
		sw.flash(fmt.Sprintf("对齐极致！sizeof = %dB（空洞仅 %dB），攻速 +55%%！", sz, pad))
	} else {
		sw.flash(fmt.Sprintf("结构体当前 %dB（空洞 %dB），继续把 int64 排一起", sz, pad))
	}
}

// Active Player Abilities
func (sw *SimWorld) TriggerManualGC() {
	if sw.GCDCooldown > 0 {
		return
	}
	sw.GCDCooldown = 9.0
	sw.HeapUsage = max(0, sw.HeapUsage-58)
	sw.GCFreezeTimer = 0
	sw.flash("并发 GC 清理完成 · Heap 已释放！")
}

func (sw *SimWorld) TriggerL1Overclock() {
	if sw.L1BoostCD > 0 {
		return
	}
	sw.L1BoostCD = 14.0
	sw.L1BoostActive = 5.0
	sw.flash("L1 缓存预取超频启动（5s 双倍射速）！")
}

func (sw *SimWorld) TriggerCircuitShield() {
	if sw.ShieldCD > 0 {
		return
	}
	sw.ShieldCD = 16.0
	sw.ShieldActive = 4.2
	sw.flash("熔断降级护盾展开（4s 免疫核心伤害 + 减速）！")
}

// Manual Click-to-Zap an Enemy directly on the 3D Computer Planet canvas!
func (sw *SimWorld) ClickEnemy(enemyID int) {
	var target *Enemy
	for _, e := range sw.Enemies {
		e.Priority = (e.ID == enemyID)
		if e.ID == enemyID {
			target = e
		}
	}
	if target == nil {
		return
	}
	if sw.ManualZapCD <= 0 {
		sw.ManualZapCD = 0.35
		dmg := 32.0
		if sw.L1BoostActive > 0 {
			dmg = 52.0
		}
		sw.damageEnemy(target, dmg, colCyan, true)
		sw.Beams = append(sw.Beams, BeamFX{
			From: sw.GopherPt, To: target.ScreenPos,
			Color: colCyan, TTL: 0.22, Max: 0.22, Overdrive: true,
		})
	}
}

func (sw *SimWorld) spawnEnemy(kind EnemyKind) {
	sw.NextEnemyID++
	scale := 1.0 + float64(sw.WaveNum-1)*0.22
	// Distribute approaches cleanly around visible upper/side space
	ang := -math.Pi*0.88 + rand.Float64()*math.Pi*1.12
	e := &Enemy{
		ID:        sw.NextEnemyID,
		Kind:      kind,
		Angle:     ang,
		Elevation: (rand.Float64() - 0.5) * 1.4,
		Dist:      12.4 + rand.Float64()*0.8,
		HitRadius: 24,
	}
	switch kind {
	case EnemyDDoS:
		e.MaxHP, e.Speed, e.Damage, e.Reward = 44*scale, 1.38, 6, 16
	case EnemyBomber:
		e.MaxHP, e.Speed, e.Damage, e.Reward = 82*scale, 0.92, 11, 24
	case EnemyGhost:
		e.MaxHP, e.Speed, e.Damage, e.Reward = 68*scale, 1.24, 10, 26
	case EnemyDisruptor:
		e.MaxHP, e.Speed, e.Damage, e.Reward = 108*scale, 0.96, 12, 32
	case EnemyJuggernaut:
		e.MaxHP, e.Speed, e.Damage, e.Reward = 210*scale, 0.68, 18, 42
	case EnemyBoss:
		e.MaxHP, e.Speed, e.Damage, e.Reward = 580*scale, 0.44, 34, 140
		e.HitRadius = 42
		e.Angle = -0.35 + (rand.Float64()-0.5)*0.4
	}
	e.HP = e.MaxHP
	sw.Enemies = append(sw.Enemies, e)
}

func (sw *SimWorld) damageEnemy(e *Enemy, dmg float64, col ui.Color, isCrit bool) {
	e.HP -= dmg
	e.HitFlash = 0.14
	txt := fmt.Sprintf("-%.0f", dmg)
	if isCrit {
		txt = "CRIT " + txt
	}
	sw.Popups = append(sw.Popups, FloatText{
		Pos:  pt2{e.ScreenPos.x + float32(rand.IntN(14)-7), e.ScreenPos.y - 14},
		Text: txt, Color: col, TTL: 0.72, Max: 0.72,
	})
}

func (sw *SimWorld) Tick(rawDt float64) {
	if rawDt > 0.08 {
		rawDt = 0.08
	}
	if sw.StatusFlashTTL > 0 {
		sw.StatusFlashTTL = max(0, sw.StatusFlashTTL-rawDt)
	}
	if sw.Paused || sw.GameOver || sw.Victory {
		return
	}
	dt := rawDt * sw.SpeedMult

	// Cooldowns & timers
	sw.GCDCooldown = max(0, sw.GCDCooldown-dt)
	sw.L1BoostCD = max(0, sw.L1BoostCD-dt)
	sw.L1BoostActive = max(0, sw.L1BoostActive-dt)
	sw.ShieldCD = max(0, sw.ShieldCD-dt)
	sw.ShieldActive = max(0, sw.ShieldActive-dt)
	sw.ManualZapCD = max(0, sw.ManualZapCD-dt)
	sw.ScreenShake = max(0, sw.ScreenShake-dt*3.5)

	// Decay VFX
	sw.decayFX(dt)

	// Spawn queue
	if sw.WaveActive && len(sw.SpawnQueue) > 0 {
		sw.SpawnTimer -= dt
		if sw.SpawnTimer <= 0 {
			sw.spawnEnemy(sw.SpawnQueue[0])
			sw.SpawnQueue = sw.SpawnQueue[1:]
			plan := WavePlans[min(sw.WaveNum-1, len(WavePlans)-1)]
			sw.SpawnTimer = plan.Interval
		}
	}

	// Check active Disruptor presence (jams unpadded turrets!)
	hasDisruptor := false
	for _, e := range sw.Enemies {
		if e.Kind == EnemyDisruptor && e.Dist < 11.2 {
			hasDisruptor = true
			break
		}
	}

	// Update live architecture telemetry across all installed turrets
	sw.recomputeArchMetrics(hasDisruptor, dt)

	// GC STW Freeze countdown
	if sw.GCFreezeTimer > 0 {
		sw.GCFreezeTimer = max(0, sw.GCFreezeTimer-dt)
		if sw.GCFreezeTimer == 0 {
			sw.HeapUsage = 28 // GC finished sweeping!
		}
	} else if sw.HeapUsage >= 100 {
		sw.GCFreezeTimer = 1.85
		sw.ScreenShake = 0.6
		sw.flash("GC STW FREEZE！非零分配炮台冻结 1.8s！")
	} else {
		// Passive gentle heap drain when below threshold
		sw.HeapUsage = max(0, sw.HeapUsage-dt*2.4)
	}

	// Move enemies toward Silicon Core
	slowMult := 1.0
	if sw.ShieldActive > 0 {
		slowMult = 0.38
	}
	alive := sw.Enemies[:0]
	for _, e := range sw.Enemies {
		e.HitFlash = max(0, e.HitFlash-dt)
		if e.HP <= 0 {
			sw.TotalKills++
			sw.Credits += e.Reward
			sw.Explosions = append(sw.Explosions, ExplosionFX{
				Pos: e.ScreenPos, Color: colAmber, TTL: 0.45, Max: 0.45, Scale: e.HitRadius / 22,
			})
			sw.Popups = append(sw.Popups, FloatText{
				Pos:  pt2{e.ScreenPos.x, e.ScreenPos.y - 24},
				Text: fmt.Sprintf("+%d 算力", e.Reward), Color: colAmber, TTL: 0.95, Max: 0.95,
			})
			continue
		}
		e.Dist -= e.Speed * slowMult * dt
		// Heap Bombers continuously leak garbage into planet Heap while alive!
		if e.Kind == EnemyBomber && e.Dist < 10.5 && sw.GCFreezeTimer <= 0 {
			sw.HeapUsage = min(100, sw.HeapUsage+dt*6.2)
		}
		// Core Impact!
		if e.Dist <= 5.75 {
			dmg := e.Damage
			if sw.ShieldActive > 0 {
				dmg = 0
				sw.Popups = append(sw.Popups, FloatText{
					Pos: e.ScreenPos, Text: "熔断格挡!", Color: colCyan, TTL: 0.85, Max: 0.85,
				})
			} else {
				sw.CoreHP = max(0, sw.CoreHP-dmg)
				sw.ScreenShake = 0.9
				sw.Popups = append(sw.Popups, FloatText{
					Pos: e.ScreenPos, Text: fmt.Sprintf("CORE -%.0f", dmg), Color: colCrimson, TTL: 1.0, Max: 1.0,
				})
				if sw.CoreHP <= 0 {
					sw.GameOver = true
					sw.WaveActive = false
					sw.flash("计算机星球核心过载崩溃！")
				}
			}
			sw.Explosions = append(sw.Explosions, ExplosionFX{
				Pos: e.ScreenPos, Color: colCrimson, TTL: 0.48, Max: 0.48, Scale: 1.35,
			})
			continue
		}
		alive = append(alive, e)
	}
	sw.Enemies = alive

	// Turret Targeting & Firing!
	for i := range sw.Slots {
		ts := &sw.Slots[i]
		ts.Recoil = max(0, ts.Recoil-dt*5)
		if ts.Kind == TurretEmpty || len(sw.Enemies) == 0 {
			continue
		}
		sp := specOf(ts.Kind)
		zeroAlloc := (ts.Kind == TurretPool && ts.Tune1) || sw.KernelGold[ts.Kind]
		if sw.GCFreezeTimer > 0 && !zeroAlloc {
			continue // Frozen by GC STW!
		}
		ts.Jammed = hasDisruptor && !(ts.Kind == TurretCache && ts.Tune1) && !sw.KernelGold[ts.Kind]
		ts.FireTimer -= dt
		if ts.FireTimer > 0 {
			continue
		}

		// Compute effective cooldown & DPS from real hardware tuning + Go Kernel Gold!
		cd := sp.BaseCD
		dps := sp.BaseDPS
		maxTargets := 1
		if ts.Tune1 {
			cd *= 0.66
			dps *= 1.38
			if ts.Kind == TurretShards {
				maxTargets = 3 // 64-shard parallel multi-beam!
			}
		}
		if ts.StructAligned24B() {
			cd *= 0.68
			dps *= 1.25
		}
		if sw.KernelGold[ts.Kind] {
			cd *= 0.62
			dps *= 1.65
			if ts.Kind == TurretShards || ts.Kind == TurretPrism {
				maxTargets = 3
			}
		}
		if ts.Jammed {
			cd *= 1.85 // False sharing MESI jam!
		}
		if sw.L1BoostActive > 0 && (ts.Tune1 || ts.StructAligned24B() || sw.KernelGold[ts.Kind]) {
			cd *= 0.55
		}
		// Lock contention slows unoptimized mutex turrets!
		if sw.LockContention > 35 && !ts.Tune1 && !sw.KernelGold[ts.Kind] {
			cd *= 1.0 + (sw.LockContention-35)/110.0
		}

		targets := sw.pickTargets(maxTargets, ts.Kind)
		if len(targets) == 0 {
			continue
		}
		ts.FireTimer = cd
		ts.Recoil = 1.0

		// Heap allocation vs sync.Pool vacuum!
		if ts.Kind == TurretPool && ts.Tune1 {
			sw.HeapUsage = max(0, sw.HeapUsage-4.2) // Zero-alloc pool vacuums planet heap!
		} else if !sw.KernelGold[ts.Kind] {
			alloc := sp.BaseAlloc
			if ts.Tune1 {
				alloc *= 0.25
			}
			sw.HeapUsage = min(100, sw.HeapUsage+alloc)
		}

		for _, tgt := range targets {
			dmg := dps * sp.BaseCD * 1.15
			isCrit := false
			// Counter-matchup hardware physics multipliers!
			switch {
			case tgt.Kind == EnemyDDoS && ts.Kind == TurretSentinel:
				dmg *= 1.85
				isCrit = true
			case tgt.Kind == EnemyBomber && ts.Kind == TurretPool:
				dmg *= 1.95
				isCrit = true
			case tgt.Kind == EnemyGhost && ts.Kind == TurretBloom:
				dmg *= 2.4
				isCrit = true
			case tgt.Kind == EnemyGhost && ts.Kind != TurretBloom && !sw.KernelGold[ts.Kind]:
				dmg *= 0.35 // Ghosts evade naive turrets!
			case tgt.Kind == EnemyDisruptor && ts.Kind == TurretCache:
				dmg *= 2.1
				isCrit = true
			case tgt.Kind == EnemyJuggernaut && ts.Kind == TurretShards:
				dmg *= 2.0
				isCrit = true
			case tgt.Kind == EnemyJuggernaut && ts.Kind != TurretShards && !sw.KernelGold[ts.Kind]:
				dmg *= 0.55 // Heavy mutex armor!
			case tgt.Kind == EnemyBoss && ts.Kind == TurretPrism:
				dmg *= 2.35
				isCrit = true
			}
			sw.damageEnemy(tgt, dmg, sp.Color, isCrit)
			if tgt.HP <= 0 {
				ts.Kills++
			}
			beamCol := sp.Color
			over := sw.KernelGold[ts.Kind] || sw.L1BoostActive > 0
			if sw.KernelGold[ts.Kind] {
				beamCol = colAmber
			}
			sw.Beams = append(sw.Beams, BeamFX{
				From: sw.SlotScreenPos[i], To: tgt.ScreenPos,
				Color: beamCol, TTL: 0.16, Max: 0.16, Overdrive: over,
			})
		}
	}

	// Wave Cleared Check!
	if sw.WaveActive && len(sw.SpawnQueue) == 0 && len(sw.Enemies) == 0 {
		sw.WaveActive = false
		bonus := 65 + sw.WaveNum*18
		sw.Credits += bonus
		if sw.WaveNum >= len(WavePlans) {
			sw.Victory = true
			sw.flash("★ 全部 10 波外星入侵已被彻底粉碎！计算机星球守卫大捷！")
		} else {
			sw.flash(fmt.Sprintf("第 %d 波守卫成功！奖励 +%d 算力，升级架构迎接下一波！", sw.WaveNum, bonus))
			sw.WaveNum++
		}
	}
}

func (sw *SimWorld) pickTargets(limit int, kind TurretKind) []*Enemy {
	if len(sw.Enemies) == 0 {
		return nil
	}
	picked := make([]*Enemy, 0, limit)
	used := map[int]bool{}
	for len(picked) < limit {
		var best *Enemy
		bestScore := -1e9
		for _, e := range sw.Enemies {
			if used[e.ID] || e.HP <= 0 {
				continue
			}
			// Closest to core gets highest score, plus priority target & counter bonus!
			score := (15.0 - e.Dist) * 10
			if e.Priority {
				score += 200
			}
			if (kind == TurretBloom && e.Kind == EnemyGhost) ||
				(kind == TurretShards && e.Kind == EnemyJuggernaut) ||
				(kind == TurretPrism && e.Kind == EnemyBoss) ||
				(kind == TurretCache && e.Kind == EnemyDisruptor) ||
				(kind == TurretPool && e.Kind == EnemyBomber) {
				score += 45
			}
			if score > bestScore {
				bestScore = score
				best = e
			}
		}
		if best == nil {
			break
		}
		used[best.ID] = true
		picked = append(picked, best)
	}
	return picked
}

func (sw *SimWorld) recomputeArchMetrics(hasDisruptor bool, dt float64) {
	turretCount := 0
	l1Sum := 0.0
	lockSum := 0.0
	for _, ts := range sw.Slots {
		if ts.Kind == TurretEmpty {
			continue
		}
		turretCount++
		l1 := 58.0
		if ts.Tune1 {
			l1 += 28
		}
		if ts.StructAligned24B() {
			l1 += 14
		}
		if sw.KernelGold[ts.Kind] {
			l1 = 99
		}
		if hasDisruptor && !(ts.Kind == TurretCache && ts.Tune1) && !sw.KernelGold[ts.Kind] {
			l1 -= 35
		}
		l1Sum += max(12, min(99, l1))

		lk := 42.0
		if ts.Tune1 || sw.KernelGold[ts.Kind] {
			lk = 4.0
		} else if len(sw.Enemies) > 3 {
			lk += float64(len(sw.Enemies)) * 5.5
		}
		lockSum += min(96, lk)
	}
	if turretCount == 0 {
		sw.L1HitRate = 50
		sw.LockContention = 0
		return
	}
	targetL1 := l1Sum / float64(turretCount)
	targetLock := lockSum / float64(turretCount)
	sw.L1HitRate += (targetL1 - sw.L1HitRate) * min(1, dt*6)
	sw.LockContention += (targetLock - sw.LockContention) * min(1, dt*6)
}

func (sw *SimWorld) decayFX(dt float64) {
	b := sw.Beams[:0]
	for _, x := range sw.Beams {
		x.TTL -= dt
		if x.TTL > 0 {
			b = append(b, x)
		}
	}
	sw.Beams = b

	ex := sw.Explosions[:0]
	for _, x := range sw.Explosions {
		x.TTL -= dt
		if x.TTL > 0 {
			ex = append(ex, x)
		}
	}
	sw.Explosions = ex

	pp := sw.Popups[:0]
	for _, x := range sw.Popups {
		x.TTL -= dt
		x.Pos.y -= float32(dt * 26)
		if x.TTL > 0 {
			pp = append(pp, x)
		}
	}
	sw.Popups = pp
}

// Helper for Go Kernel Overclock lookup
func kernelWaveFor(kind TurretKind, all []invasion.Wave) invasion.Wave {
	idx := specOf(kind).KernelWave
	if idx < 0 || idx >= len(all) {
		return all[0]
	}
	return all[idx]
}
