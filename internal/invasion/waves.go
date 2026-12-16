// Package invasion defines the 8 orbital alien invasion waves, middleware weapons,
// real Go benchmark test harnesses, and orbital tech upgrades.
package invasion

import "arcchain/internal/bench"

type BeamStyle string

const (
	BeamCyan    BeamStyle = "cyan"    // Zero-Alloc Parser laser
	BeamAmber   BeamStyle = "amber"   // L1 Cache-Line Pulse
	BeamGold    BeamStyle = "gold"    // Memory-Aligned SoA Ray
	BeamEmerald BeamStyle = "emerald" // sync.Pool Recycling Rail
	BeamShield  BeamStyle = "shield"  // Lock-Free Token Bucket Barrier
	BeamViolet  BeamStyle = "violet"  // Bloom Filter Hex Grid
	BeamCobalt  BeamStyle = "cobalt"  // 64-Shard Parallel Barrage
	BeamNova    BeamStyle = "nova"    // Singleflight + Ring Nova
)

type Wave struct {
	ID            string
	Number        int
	CodeName      string
	AlienName     string
	AlienCount    int
	WeaponName    string
	MiddlewareTag string
	Beam          BeamStyle
	Brief         string // 1 concise sentence: exact engineering objective
	HardwareFact  string // 1-2 crisp lines on underlying CPU / Memory / Runtime physics
	SLAText       string // compact numeric SLA target badge line
	SLA           bench.SLA
	Starter       string    // naive Go implementation (slow / alloc-heavy / contended)
	Reference     string    // bare-metal GOLD Go solution
	Hints         [2]string // concise engineering hints
	Harness       string    // real Go defense_test.go
}

type TechUpgrade struct {
	ID    string
	Name  string
	Tag   string
	Cost  int
	Brief string
}

var TechTree = []TechUpgrade{
	{
		ID: "escape_lens", Name: "逃逸分析雷达 (-gcflags=-m)", Tag: "RUNTIME", Cost: 100,
		Brief: "实时高亮 solution.go 中触发堆逃逸的具体行号，精准消灭 allocs/op。",
	},
	{
		ID: "cache_probe", Name: "L1 缓存行透视镜 (64B)", Tag: "CPU ARCH", Cost: 150,
		Brief: "显示结构体逐字节偏移、红色 Padding 空洞与 64B 缓存行利用率。",
	},
	{
		ID: "overclock_shield", Name: "行星双层能量护盾", Tag: "ORBITAL", Cost: 200,
		Brief: "体素地球升级双环护盾与金色轨道粒子炮台，大幅提升火力视觉。",
	},
	{
		ID: "hint_decrypt", Name: "底层优化蓝图库", Tag: "INTEL", Cost: 250,
		Brief: "解锁全部波次的架构级优化思路与参考方案对比权限。",
	},
}

func AllWaves() []Wave {
	return []Wave{
		wave01ZeroAllocParser(),
		wave02FalseSharing(),
		wave03StructAlignment(),
		wave04SyncPoolArena(),
		wave05LockFreeTokenBucket(),
		wave06BloomFilter(),
		wave07ShardedCache(),
		wave08SingleflightRing(),
	}
}

// ==================== WAVE 01: Zero-Alloc Protocol Parser ====================
func wave01ZeroAllocParser() Wave {
	return Wave{
		ID:            "w1-parser",
		Number:        1,
		CodeName:      "W1 · 协议洪水",
		AlienName:     "字节流轰炸舰群",
		AlienCount:    12,
		WeaponName:    "零分配协议解析炮",
		MiddlewareTag: "Net / Parser",
		Beam:          BeamCyan,
		Brief:         `将外星报文 "id=42;dmg=900;lvl=7" 解析进 Packet，消灭所有堆分配。`,
		HardwareFact:  "strings.Split 每次分配切片逃逸到堆；10万包/秒将填满 Eden 区并触发 GC STW 冻结炮台。",
		SLAText:       "GOLD: 0 allocs/op · 0 B/op · ≤ 90 ns/op",
		SLA: bench.SLA{
			BronzeNs:     650,
			SilverNs:     180,
			GoldNs:       90,
			SilverAllocs: 1,
			GoldAllocs:   0,
		},
		Starter: `package defense

import (
	"strconv"
	"strings"
)

type Packet struct {
	ID  int
	Dmg int
	Lvl int
}

// 优化目标：0 allocs/op、0 B/op，彻底干掉 strings.Split 造成的堆分配
func ParsePacket(raw string) (Packet, bool) {
	parts := strings.Split(raw, ";")
	if len(parts) != 3 {
		return Packet{}, false
	}
	var p Packet
	for _, kv := range parts {
		pair := strings.Split(kv, "=")
		if len(pair) != 2 {
			return Packet{}, false
		}
		v, err := strconv.Atoi(pair[1])
		if err != nil {
			return Packet{}, false
		}
		switch pair[0] {
		case "id":
			p.ID = v
		case "dmg":
			p.Dmg = v
		case "lvl":
			p.Lvl = v
		default:
			return Packet{}, false
		}
	}
	return p, true
}
`,
		Reference: `package defense

type Packet struct {
	ID  int
	Dmg int
	Lvl int
}

func parseIntFast(s string, i int) (int, int, bool) {
	if i >= len(s) || s[i] < '0' || s[i] > '9' {
		return 0, i, false
	}
	n := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		n = n*10 + int(s[i]-'0')
		i++
	}
	return n, i, true
}

func ParsePacket(raw string) (Packet, bool) {
	// 单次线性扫描字节，纯寄存器运算：0 allocs/op, 0 B/op
	var p Packet
	i, n := 0, len(raw)
	seen := 0
	for i < n {
		kStart := i
		for i < n && raw[i] != '=' {
			i++
		}
		if i >= n {
			return Packet{}, false
		}
		key := raw[kStart:i]
		i++ // skip '='
		val, next, ok := parseIntFast(raw, i)
		if !ok {
			return Packet{}, false
		}
		i = next
		switch key {
		case "id":
			p.ID = val
		case "dmg":
			p.Dmg = val
		case "lvl":
			p.Lvl = val
		default:
			return Packet{}, false
		}
		seen++
		if i < n {
			if raw[i] != ';' {
				return Packet{}, false
			}
			i++
		}
	}
	return p, seen == 3
}
`,
		Hints: [2]string{
			"用下标 i 单次遍历 raw 字符串，用 raw[start:end] 零拷贝切分 key，避免 strings.Split。",
			"解析纯数字时手写循环 n = n*10 + int(raw[i]-'0')，全程停留在 CPU 寄存器中，0 allocs/op。",
		},
		Harness: `package defense

import "testing"

func TestDefense(t *testing.T) {
	cases := []struct {
		raw  string
		want Packet
		ok   bool
	}{
		{"id=42;dmg=900;lvl=7", Packet{42, 900, 7}, true},
		{"lvl=3;id=108;dmg=25", Packet{108, 25, 3}, true},
		{"id=0;dmg=0;lvl=1", Packet{0, 0, 1}, true},
		{"id=42;dmg=bad;lvl=1", Packet{}, false},
		{"id=42;dmg=10", Packet{}, false},
		{"foo=1;dmg=2;lvl=3", Packet{}, false},
	}
	for _, tc := range cases {
		got, ok := ParsePacket(tc.raw)
		if ok != tc.ok || (ok && got != tc.want) {
			t.Fatalf("@FAIL ParsePacket(%q) = (%+v, %v), want (%+v, %v)", tc.raw, got, ok, tc.want, tc.ok)
		}
	}
}

var sinkPacket Packet

func BenchmarkDefense(b *testing.B) {
	raw := "id=4281;dmg=9050;lvl=17"
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p, _ := ParsePacket(raw)
		sinkPacket = p
	}
}
`,
	}
}

// ==================== WAVE 02: CPU L1 False Sharing ====================
func wave02FalseSharing() Wave {
	return Wave{
		ID:            "w2-falsesharing",
		Number:        2,
		CodeName:      "W2 · 伪共享震荡",
		AlienName:     "MESI 震荡巡洋舰",
		AlienCount:    10,
		WeaponName:    "L1 缓存行防伪共享炮",
		MiddlewareTag: "CPU / Cache Line",
		Beam:          BeamAmber,
		Brief:         "8 核并行累加不同槽位计数器；消除 L1 Cache Line 伪共享，使 Slot ≥ 64B。",
		HardwareFact:  "x86/ARM 缓存行宽 64 字节。8 个相邻 int64 共挤 1 条缓存行，多核并发写会触发 MESI 协议疯狂失效互抢！",
		SLAText:       "GOLD: sizeof(Slot) ≥ 64B · 0 allocs · ≤ 15 ns/op (并行)",
		SLA: bench.SLA{
			BronzeNs:     80,
			SilverNs:     20,
			GoldNs:       15,
			SilverAllocs: 0,
			GoldAllocs:   0,
			MinSlotSz:    64,
		},
		Starter: `package defense

import "sync/atomic"

// 8 个 atomic.Int64 紧挨着只占 64 字节——全部挤在一条 L1 Cache Line 里！
// 提示：给 Slot 填充字节，让每个核独占 64 字节缓存行。
type Slot struct {
	V atomic.Int64
}

type ShardedCounter struct {
	Slots [8]Slot
}

func (c *ShardedCounter) Inc(workerID int) {
	c.Slots[workerID&7].V.Add(1)
}

func (c *ShardedCounter) Total() int64 {
	var sum int64
	for i := range c.Slots {
		sum += c.Slots[i].V.Load()
	}
	return sum
}
`,
		Reference: `package defense

import "sync/atomic"

// 每个 Slot 占满 64 字节（8B atomic.Int64 + 56B padding），彻底隔离各核 L1 缓存行
type Slot struct {
	V atomic.Int64
	_ [56]byte
}

type ShardedCounter struct {
	Slots [8]Slot
}

func (c *ShardedCounter) Inc(workerID int) {
	c.Slots[workerID&7].V.Add(1)
}

func (c *ShardedCounter) Total() int64 {
	var sum int64
	for i := range c.Slots {
		sum += c.Slots[i].V.Load()
	}
	return sum
}
`,
		Hints: [2]string{
			"一个 atomic.Int64 占 8 字节，一条 CPU L1 缓存行是 64 字节。差多少字节？",
			"在 Slot 结构体里加上 `_ [56]byte`，让 unsafe.Sizeof(Slot{}) == 64。",
		},
		Harness: `package defense

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"unsafe"
)

func TestDefense(t *testing.T) {
	sz := int(unsafe.Sizeof(Slot{}))
	fmt.Printf("@METRIC slot_size=%d\n", sz)
	fmt.Printf("@METRIC struct_size=%d\n", sz)
	fmt.Printf("@METRIC optimal_size=64\n")
	if sz < 64 {
		fmt.Printf("@METRIC padding_bytes=%d\n", 64-sz)
	} else {
		fmt.Printf("@METRIC padding_bytes=0\n")
	}
	var c ShardedCounter
	var wg sync.WaitGroup
	for w := 0; w < 8; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 10000; i++ {
				c.Inc(id)
			}
		}(w)
	}
	wg.Wait()
	if got := c.Total(); got != 80000 {
		t.Fatalf("@FAIL Total() = %d, want 80000", got)
	}
}

func BenchmarkDefense(b *testing.B) {
	var c ShardedCounter
	var gid atomic.Int64
	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		id := int(gid.Add(1) - 1)
		for pb.Next() {
			c.Inc(id)
		}
	})
}
`,
	}
}

// ==================== WAVE 03: Struct Memory Alignment & Cache Locality ====================
func wave03StructAlignment() Wave {
	return Wave{
		ID:            "w3-alignment",
		Number:        3,
		CodeName:      "W3 · 字节对齐穿甲",
		AlienName:     "穿甲实体集群 (4096)",
		AlienCount:    16,
		WeaponName:    "内存对齐粒子束",
		MiddlewareTag: "Memory / Alignment",
		Beam:          BeamGold,
		Brief:         "重排 Alien 字段把结构体从 40B 压到 24B，并零分配高速扫描 4096 艘敌舰血量。",
		HardwareFact:  "64 位 CPU 要求 int64 按 8 字节对齐。bool 与 int64 穿插会产生 16B 红色空洞，浪费 40% L1 缓存带宽！",
		SLAText:       "GOLD: sizeof(Alien) ≤ 24B · 0 allocs · ≤ 5500 ns/op",
		SLA: bench.SLA{
			BronzeNs:     25000,
			SilverNs:     9000,
			GoldNs:       5500,
			SilverAllocs: 0,
			GoldAllocs:   0,
			MaxStructSz:  24,
		},
		Starter: `package defense

// 当前字段顺序导致严重的内存对齐空洞（40 字节）！
// 提示：按字段大小从大到小排列（int64 -> bool/byte），观察右侧字节布局图。
type Alien struct {
	Active bool
	HP     int64
	Shield bool
	Armor  int64
	Tag    byte
}

// 统计所有 Active == true 敌舰的 (HP + Armor) 总和
func SumActivePower(fleet []Alien) int64 {
	var total int64
	// 提示：值拷贝 range 会复制整个结构体，试试用下标访问避免多余拷贝
	for _, a := range fleet {
		if a.Active {
			total += a.HP + a.Armor
		}
	}
	return total
}
`,
		Reference: `package defense

// 按对齐大小降序排列：8 + 8 + 1 + 1 + 1 (+5B 尾对齐) = 24 字节，节省 40% 内存！
type Alien struct {
	HP     int64
	Armor  int64
	Active bool
	Shield bool
	Tag    byte
}

func SumActivePower(fleet []Alien) int64 {
	var total int64
	for i := range fleet {
		if fleet[i].Active {
			total += fleet[i].HP + fleet[i].Armor
		}
	}
	return total
}
`,
		Hints: [2]string{
			"把两个 8 字节的 int64（HP、Armor）放最前面，三个 1 字节字段（Active、Shield、Tag）紧挨着放后面。",
			"结构体大小会从 40B 立刻降到 24B；扫描循环用 for i := range fleet 避免结构体按值拷贝。",
		},
		Harness: `package defense

import (
	"fmt"
	"reflect"
	"testing"
	"unsafe"
)

func TestDefense(t *testing.T) {
	var a Alien
	totalSz := int(unsafe.Sizeof(a))
	rt := reflect.TypeOf(a)
	used := 0
	for i := 0; i < rt.NumField(); i++ {
		f := rt.Field(i)
		used += int(f.Type.Size())
		fmt.Printf("@LAYOUT %s:%s:%d:%d\n", f.Name, f.Type.Name(), f.Offset, f.Type.Size())
	}
	fmt.Printf("@METRIC struct_size=%d\n", totalSz)
	fmt.Printf("@METRIC optimal_size=24\n")
	fmt.Printf("@METRIC padding_bytes=%d\n", totalSz-used)

	fleet := []Alien{
		{Active: true, HP: 100, Armor: 20, Shield: true, Tag: 1},
		{Active: false, HP: 500, Armor: 50},
		{Active: true, HP: 30, Armor: 10},
	}
	if got := SumActivePower(fleet); got != 160 {
		t.Fatalf("@FAIL SumActivePower = %d, want 160", got)
	}
}

var sinkPower int64

func BenchmarkDefense(b *testing.B) {
	fleet := make([]Alien, 4096)
	for i := range fleet {
		fleet[i] = Alien{
			Active: i%3 != 0,
			HP:     int64(50 + i%100),
			Armor:  int64(10 + i%20),
			Shield: i%2 == 0,
			Tag:    byte(i),
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkPower = SumActivePower(fleet)
	}
}
`,
	}
}

// ==================== WAVE 04: sync.Pool Zero-GC Buffer Arena ====================
func wave04SyncPoolArena() Wave {
	return Wave{
		ID:            "w4-syncpool",
		Number:        4,
		CodeName:      "W4 · GC 停顿母舰",
		AlienName:     "堆分配轰炸母舰",
		AlienCount:    12,
		WeaponName:    "sync.Pool 零 GC 电磁炮",
		MiddlewareTag: "Runtime / sync.Pool",
		Beam:          BeamEmerald,
		Brief:         `将 (id, dmg, ts) 拼装为 "ATK:<id>:<dmg>:<ts>" 并算出 FNV-1a 64位校验和，做到 0 allocs/op。`,
		HardwareFact:  "fmt.Sprintf 每次触发接口装箱与堆逃逸；用 sync.Pool 复用 *[]byte + strconv.AppendInt 彻底静音 GC！",
		SLAText:       "GOLD: 0 allocs/op · 0 B/op · ≤ 160 ns/op",
		SLA: bench.SLA{
			BronzeNs:     900,
			SilverNs:     320,
			GoldNs:       160,
			SilverAllocs: 1,
			GoldAllocs:   0,
		},
		Starter: `package defense

import (
	"fmt"
	"hash/fnv"
)

// 优化目标：消除 fmt.Sprintf 与 fnv.New64a() 每次调用的堆分配（0 allocs/op）
func FrameChecksum(id, dmg, ts int64) uint64 {
	msg := fmt.Sprintf("ATK:%d:%d:%d", id, dmg, ts)
	h := fnv.New64a()
	h.Write([]byte(msg))
	return h.Sum64()
}
`,
		Reference: `package defense

import (
	"strconv"
	"sync"
)

const (
	fnvOffset64 = 14695981039346656037
	fnvPrime64  = 1099511628211
)

var bufPool = sync.Pool{
	New: func() any {
		b := make([]byte, 0, 64)
		return &b
	},
}

func FrameChecksum(id, dmg, ts int64) uint64 {
	bp := bufPool.Get().(*[]byte)
	b := (*bp)[:0]
	b = append(b, "ATK:"...)
	b = strconv.AppendInt(b, id, 10)
	b = append(b, ':')
	b = strconv.AppendInt(b, dmg, 10)
	b = append(b, ':')
	b = strconv.AppendInt(b, ts, 10)

	var h uint64 = fnvOffset64
	for _, c := range b {
		h ^= uint64(c)
		h *= fnvPrime64
	}
	*bp = b
	bufPool.Put(bp)
	return h
}
`,
		Hints: [2]string{
			"sync.Pool 存指针 *[]byte（存值 []byte 会导致 slice header 装箱逃逸，产生 1 alloc/op！）。",
			"用 strconv.AppendInt 写入复用 buffer，并直接内联 FNV-1a 循环：offset=14695981039346656037, prime=1099511628211。",
		},
		Harness: `package defense

import (
	"fmt"
	"hash/fnv"
	"testing"
)

func refFNV(id, dmg, ts int64) uint64 {
	h := fnv.New64a()
	h.Write([]byte(fmt.Sprintf("ATK:%d:%d:%d", id, dmg, ts)))
	return h.Sum64()
}

func TestDefense(t *testing.T) {
	cases := [][3]int64{{1, 50, 1000}, {999999, 42, 1700000001}, {0, 0, 0}}
	for _, c := range cases {
		got := FrameChecksum(c[0], c[1], c[2])
		want := refFNV(c[0], c[1], c[2])
		if got != want {
			t.Fatalf("@FAIL FrameChecksum(%d,%d,%d) = %x, want %x", c[0], c[1], c[2], got, want)
		}
	}
}

var sinkHash uint64

func BenchmarkDefense(b *testing.B) {
	// Warm pool once before measuring steady-state zero-alloc firing
	_ = FrameChecksum(1, 2, 3)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkHash = FrameChecksum(int64(i), 900, 1730000000+int64(i))
	}
}
`,
	}
}

// ==================== WAVE 05: Lock-Free CAS Token Bucket ====================
func wave05LockFreeTokenBucket() Wave {
	return Wave{
		ID:            "w5-tokenbucket",
		Number:        5,
		CodeName:      "W5 · DDoS 蝗虫潮",
		AlienName:     "百万级 DDoS 蝗虫群",
		AlienCount:    18,
		WeaponName:    "无锁原子令牌桶脉冲盾",
		MiddlewareTag: "Sentinel / CAS",
		Beam:          BeamShield,
		Brief:         "实现 64 路多 IP 令牌桶 Allow(ip, nowNs) bool；用无锁原子 CAS 替代全局互斥锁，扛住多核洪峰。",
		HardwareFact:  "高并发下 sync.Mutex 触发 futex 阻塞与 goroutine 调度切换；单字 atomic CAS 在用户态自旋即可完成限流！",
		SLAText:       "GOLD: 多 IP 无锁 GCRA · 并发线性一致 · 0 allocs · ≤ 18 ns/op (并行)",
		SLA: bench.SLA{
			BronzeNs:     140,
			SilverNs:     40,
			GoldNs:       18,
			SilverAllocs: 0,
			GoldAllocs:   0,
		},
		Starter: `package defense

import "sync"

// 64 路多 IP 令牌桶限流器：每个 IP 桶容量 capacity、每秒补充 ratePerSec 枚令牌。
// 当前用一把全局 sync.Mutex 保护所有 64 个桶，多核高并发下严重锁竞争！
// 优化目标：用无锁 GCRA（单 atomic.Int64 + 64B 缓存行填充）彻底消灭锁竞争！
type bucket struct {
	tokens int64
	lastNs int64
}

type TokenBucket struct {
	mu         sync.Mutex
	capacity   int64
	intervalNs int64
	buckets    [64]bucket
}

func NewTokenBucket(capacity, ratePerSec int64, startNs int64) *TokenBucket {
	tb := &TokenBucket{
		capacity:   capacity,
		intervalNs: 1_000_000_000 / ratePerSec,
	}
	for i := range tb.buckets {
		tb.buckets[i] = bucket{tokens: capacity, lastNs: startNs}
	}
	return tb
}

func (tb *TokenBucket) Allow(ip uint64, nowNs int64) bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	b := &tb.buckets[ip&63]
	if nowNs > b.lastNs {
		add := (nowNs - b.lastNs) / tb.intervalNs
		if add > 0 {
			b.tokens += add
			if b.tokens > tb.capacity {
				b.tokens = tb.capacity
			}
			b.lastNs += add * tb.intervalNs
		}
	}
	if b.tokens <= 0 {
		return false
	}
	b.tokens--
	return true
}
`,
		Reference: `package defense

import "sync/atomic"

// 64 路独立缓存行填充的无锁 GCRA 令牌桶：
// 每条桶只需 1 个 atomic.Int64 记录「虚拟释放时间 TAT」，单次 CAS 严格等价令牌桶，零锁零伪共享！
type gcraSlot struct {
	tat atomic.Int64
	_   [56]byte
}

type TokenBucket struct {
	burstNs    int64
	intervalNs int64
	slots      [64]gcraSlot
}

func NewTokenBucket(capacity, ratePerSec int64, startNs int64) *TokenBucket {
	interval := 1_000_000_000 / ratePerSec
	tb := &TokenBucket{
		burstNs:    capacity * interval,
		intervalNs: interval,
	}
	for i := range tb.slots {
		tb.slots[i].tat.Store(startNs)
	}
	return tb
}

func (tb *TokenBucket) Allow(ip uint64, nowNs int64) bool {
	slot := &tb.slots[ip&63]
	for {
		cur := slot.tat.Load()
		base := cur
		if nowNs > base {
			base = nowNs
		}
		next := base + tb.intervalNs
		if next-nowNs > tb.burstNs {
			return false
		}
		if slot.tat.CompareAndSwap(cur, next) {
			return true
		}
	}
}
`,
		Hints: [2]string{
			"用 [64]gcraSlot（每槽 1 个 atomic.Int64 + _ [56]byte 防伪共享）按 ip&63 分桶，干掉全局 sync.Mutex。",
			"GCRA 核心：base = max(tat, nowNs)，next = base + interval；只要 next - nowNs <= capacity*interval 就 CAS(cur, next)。",
		},
		Harness: `package defense

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestDefense(t *testing.T) {
	// 1. Exact burst capacity & refill verification on single IP
	tb := NewTokenBucket(10, 100, 1_000_000_000) // interval = 10ms
	for i := 0; i < 10; i++ {
		if !tb.Allow(7, 1_000_000_000) {
			t.Fatalf("@FAIL 突发第 %d 次请求被错误拒绝（容量为 10）", i+1)
		}
	}
	if tb.Allow(7, 1_000_000_000) {
		t.Fatalf("@FAIL 令牌耗尽后第 11 次请求不应放行")
	}
	for i := 0; i < 3; i++ {
		if !tb.Allow(7, 1_035_000_000) {
			t.Fatalf("@FAIL 经过 35ms 应补充 3 枚令牌，第 %d 次放行失败", i+1)
		}
	}
	if tb.Allow(7, 1_035_000_000) {
		t.Fatalf("@FAIL 补充的 3 枚令牌用完后不应继续放行")
	}

	// 2. 16-goroutine concurrency exactness test on same IP: MUST allow EXACTLY 500!
	tb2 := NewTokenBucket(500, 1000, 5_000_000_000)
	var allowed atomic.Int64
	var wg sync.WaitGroup
	for g := 0; g < 16; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				if tb2.Allow(42, 5_000_000_000) {
					allowed.Add(1)
				}
			}
		}()
	}
	wg.Wait()
	if got := allowed.Load(); got != 500 {
		t.Fatalf("@FAIL 并发竞争下放行了 %d 次，严格上限应为 500（存在并发超发或竞态）", got)
	}
}

func BenchmarkDefense(b *testing.B) {
	tb := NewTokenBucket(1000, 1_000_000, 1_000_000_000)
	var gid atomic.Uint64
	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		ip := gid.Add(1) * 13
		now := int64(1_000_000_000)
		for pb.Next() {
			ip++
			now += 200
			_ = tb.Allow(ip, now)
		}
	})
}
`,
	}
}

// ==================== WAVE 06: L1-Resident Bitset Bloom Filter ====================
func wave06BloomFilter() Wave {
	return Wave{
		ID:            "w6-bloom",
		Number:        6,
		CodeName:      "W6 · 缓存穿透幽灵",
		AlienName:     "幽灵伪造 ID 舰队",
		AlienCount:    16,
		WeaponName:    "L1 位图布隆拦截网",
		MiddlewareTag: "Redis / Bloom",
		Beam:          BeamViolet,
		Brief:         "用位图 []uint64 与双重哈希实现布隆过滤器，拦截 >98% 幽灵 ID 且 0 漏判。",
		HardwareFact:  "65536 bit 位图仅占 8 KB，可完整驻留 CPU 32KB L1d 缓存！用移位 h>>6 和掩码 1<<(h&63) 取代大 map。",
		SLAText:       "GOLD: 内存 ≤ 16KB (L1 驻留) · 0% 漏判 · <2% 误判 · ≤ 15 ns/op",
		SLA: bench.SLA{
			BronzeNs:     120,
			SilverNs:     35,
			GoldNs:       15,
			SilverAllocs: 0,
			GoldAllocs:   0,
		},
		Starter: `package defense

// 当前使用大 map 存储所有 ID，内存开销大且哈希桶指针跳转容易 L1 Miss。
// 优化目标：改用定长 [1024]uint64（65536 bits = 8KB）位图 + 3 次双重哈希位运算！
type Bloom struct {
	set map[uint64]struct{}
}

func NewBloom() *Bloom {
	return &Bloom{set: make(map[uint64]struct{}, 4096)}
}

func (b *Bloom) Add(id uint64) {
	b.set[id] = struct{}{}
}

func (b *Bloom) MightContain(id uint64) bool {
	_, ok := b.set[id]
	return ok
}
`,
		Reference: `package defense

// 1024 * 64 = 65536 bits = 8 KB，完整驻留 CPU L1d 缓存！
// 双重哈希 h1 + i*h2 生成 4 个探针位，4000 个 Key 时理论误判率 < 0.7%，0 allocs/op。
type Bloom struct {
	bits [1024]uint64
}

func NewBloom() *Bloom {
	return &Bloom{}
}

func mix64(x uint64) uint64 {
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	x ^= x >> 31
	return x
}

func (b *Bloom) Add(id uint64) {
	h1 := mix64(id)
	h2 := mix64(id ^ 0x9e3779b97f4a7c15)
	for i := uint64(0); i < 4; i++ {
		pos := (h1 + i*h2) & 65535
		b.bits[pos>>6] |= 1 << (pos & 63)
	}
}

func (b *Bloom) MightContain(id uint64) bool {
	h1 := mix64(id)
	h2 := mix64(id ^ 0x9e3779b97f4a7c15)
	for i := uint64(0); i < 4; i++ {
		pos := (h1 + i*h2) & 65535
		if b.bits[pos>>6]&(1<<(pos&63)) == 0 {
			return false
		}
	}
	return true
}
`,
		Hints: [2]string{
			"把结构改成 bits [1024]uint64（总计 65536 位，刚好 2 的 16 次方，可用 & 65535 取模）。",
			"用 SplitMix64 算出 h1、h2，取 4 个位 pos := (h1 + i*h2) & 65535，设置 bits[pos>>6] |= 1 << (pos&63)。",
		},
		Harness: `package defense

import (
	"fmt"
	"runtime"
	"testing"
	"unsafe"
)

func TestDefense(t *testing.T) {
	runtime.GC()
	var m1, m2 runtime.MemStats
	runtime.ReadMemStats(&m1)

	bf := NewBloom()
	for i := uint64(1); i <= 4000; i++ {
		bf.Add(i * 17)
	}
	runtime.ReadMemStats(&m2)
	allocBytes := int64(m2.TotalAlloc - m1.TotalAlloc)
	fmt.Printf("@METRIC bloom_mem=%dB\n", allocBytes)
	fmt.Printf("@METRIC struct_size=%d\n", int(unsafe.Sizeof(*bf)))
	if allocBytes > 16384 {
		t.Fatalf("@FAIL 内存爆表！4000 个 Key 占用了 %d B（上限 16 KB 以驻留 CPU L1d 缓存），不能直接用大 map！", allocBytes)
	}
	// 1. Zero false negatives allowed!
	for i := uint64(1); i <= 4000; i++ {
		if !bf.MightContain(i * 17) {
			t.Fatalf("@FAIL 发生漏判（False Negative）：已加入的 ID %d 返回了 false！", i*17)
		}
	}
	// 2. False positive rate on 10,000 phantom IDs must be < 2%
	fp := 0
	for i := uint64(1); i <= 10000; i++ {
		if bf.MightContain(1_000_000 + i*13) {
			fp++
		}
	}
	fmt.Printf("@METRIC fp_rate=%.2f%%\n", float64(fp)/100.0)
	if fp > 200 {
		t.Fatalf("@FAIL 误判率过高：%d / 10000（需 < 2%%）", fp)
	}
}

var sinkBool bool

func BenchmarkDefense(b *testing.B) {
	bf := NewBloom()
	for i := uint64(1); i <= 4000; i++ {
		bf.Add(i * 17)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkBool = bf.MightContain(1_000_000 + uint64(i)*13)
	}
}
`,
	}
}

// ==================== WAVE 07: 64-Shard Concurrent Cache ====================
func wave07ShardedCache() Wave {
	return Wave{
		ID:            "w7-shardedcache",
		Number:        7,
		CodeName:      "W7 · 锁竞争巨兽",
		AlienName:     "死锁巨兽航母",
		AlienCount:    14,
		WeaponName:    "64 分片并发缓存阵",
		MiddlewareTag: "BigCache / Sharding",
		Beam:          BeamCobalt,
		Brief:         "把全局单锁缓存拆成 64 分片 + RWMutex + 缓存行隔离，扛住 8 核读写混合冲击。",
		HardwareFact:  "单把 sync.Mutex 让多核串行排队；按 key&63 拆为 64 个带 RWMutex 的独立分片，锁冲突概率骤降 64 倍！",
		SLAText:       "GOLD: 多核读写安全 · 0 allocs · ≤ 25 ns/op (并行)",
		SLA: bench.SLA{
			BronzeNs:     120,
			SilverNs:     35,
			GoldNs:       25,
			SilverAllocs: 0,
			GoldAllocs:   0,
		},
		Starter: `package defense

import "sync"

// 单把全局 Mutex 在多核混合读写下严重阻塞！
// 优化目标：拆分成 [64]shard，每片独立 sync.RWMutex 并加缓存行填充。
type RadarCache struct {
	mu   sync.Mutex
	data map[uint64]uint64
}

func NewRadarCache() *RadarCache {
	return &RadarCache{data: make(map[uint64]uint64, 4096)}
}

func (c *RadarCache) Set(k, v uint64) {
	c.mu.Lock()
	c.data[k] = v
	c.mu.Unlock()
}

func (c *RadarCache) Get(k uint64) (uint64, bool) {
	c.mu.Lock()
	v, ok := c.data[k]
	c.mu.Unlock()
	return v, ok
}
`,
		Reference: `package defense

import "sync"

type shard struct {
	mu   sync.RWMutex
	data map[uint64]uint64
	_    [40]byte // 防止相邻分片锁发生伪共享
}

type RadarCache struct {
	shards [64]shard
}

func NewRadarCache() *RadarCache {
	c := &RadarCache{}
	for i := range c.shards {
		c.shards[i].data = make(map[uint64]uint64, 64)
	}
	return c
}

func (c *RadarCache) Set(k, v uint64) {
	s := &c.shards[k&63]
	s.mu.Lock()
	s.data[k] = v
	s.mu.Unlock()
}

func (c *RadarCache) Get(k uint64) (uint64, bool) {
	s := &c.shards[k&63]
	s.mu.RLock()
	v, ok := s.data[k]
	s.mu.RUnlock()
	return v, ok
}
`,
		Hints: [2]string{
			"定义 shards [64]shard，每个 shard 拥有自己的 sync.RWMutex 和 map[uint64]uint64。",
			"读操作用 RLock/RUnlock，按 k&63 路由分片，并在 shard 末尾加 _ [40]byte 防止锁的伪共享。",
		},
		Harness: `package defense

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestDefense(t *testing.T) {
	c := NewRadarCache()
	var wg sync.WaitGroup
	for g := 0; g < 16; g++ {
		wg.Add(1)
		go func(id uint64) {
			defer wg.Done()
			for i := uint64(0); i < 500; i++ {
				k := id*1000 + i
				c.Set(k, k*3)
				v, ok := c.Get(k)
				if !ok || v != k*3 {
					t.Errorf("@FAIL Get(%d) = (%d,%v), want (%d,true)", k, v, ok, k*3)
					return
				}
			}
		}(uint64(g))
	}
	wg.Wait()
}

func BenchmarkDefense(b *testing.B) {
	c := NewRadarCache()
	for i := uint64(0); i < 2048; i++ {
		c.Set(i, i*7)
	}
	var seq atomic.Uint64
	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		k := seq.Add(1) * 131
		for pb.Next() {
			k++
			key := k & 2047
			if k&7 == 0 {
				c.Set(key, k)
			} else {
				_, _ = c.Get(key)
			}
		}
	})
}
`,
	}
}

// ==================== WAVE 08 BOSS: Singleflight + Power-of-2 Ring Disruptor ====================
func wave08SingleflightRing() Wave {
	return Wave{
		ID:            "w8-boss-singleflight",
		Number:        8,
		CodeName:      "W8 BOSS · 惊群死星",
		AlienName:     "THUNDERING HERD 死星母舰",
		AlienCount:    20,
		WeaponName:    "归并熔断环形轨道炮",
		MiddlewareTag: "Singleflight + Ring",
		Beam:          BeamNova,
		Brief:         "1) 用 2 的幂环形缓冲实现 0 allocs Push/Pop；2) 用 Singleflight 让 64 并发同 Key 查询只执行 1 次计算！",
		HardwareFact:  "缓存击穿瞬间 64 并发打爆后端；Singleflight 用 sync.WaitGroup 合并同飞请求，环形队列用 &mask 代替取模和切片搬移！",
		SLAText:       "GOLD: 上游调用 = 1 次 · Ring 0 allocs · ≤ 25 ns/op",
		SLA: bench.SLA{
			BronzeNs:     150,
			SilverNs:     50,
			GoldNs:       25,
			SilverAllocs: 0,
			GoldAllocs:   0,
		},
		Starter: `package defense

import "sync"

// 1. 环形队列（固定容量 1024）：当前切片写法每次 Pop 都会引发底层数组搬移与分配！
type Ring struct {
	q []uint64
}

func NewRing() *Ring {
	return &Ring{q: make([]uint64, 0, 1024)}
}

func (r *Ring) Push(v uint64) bool {
	if len(r.q) >= 1024 {
		return false
	}
	r.q = append(r.q, v)
	return true
}

func (r *Ring) Pop() (uint64, bool) {
	if len(r.q) == 0 {
		return 0, false
	}
	v := r.q[0]
	r.q = append([]uint64(nil), r.q[1:]...)
	return v, true
}

// 2. Singleflight：把相同 key 的并发请求合并为 1 次 fn() 调用
type Group struct {
	mu sync.Mutex
}

func (g *Group) Do(key string, fn func() int64) int64 {
	// 当前未做请求归并：64 个并发全打到了 fn() 上！
	return fn()
}
`,
		Reference: `package defense

import "sync"

// Power-of-2 定长环形缓冲：位掩码 & 1023 零分配循环读写！
type Ring struct {
	buf  [1024]uint64
	head uint64
	tail uint64
}

func NewRing() *Ring {
	return &Ring{}
}

func (r *Ring) Push(v uint64) bool {
	if r.tail-r.head >= 1024 {
		return false
	}
	r.buf[r.tail&1023] = v
	r.tail++
	return true
}

func (r *Ring) Pop() (uint64, bool) {
	if r.head == r.tail {
		return 0, false
	}
	v := r.buf[r.head&1023]
	r.head++
	return v, true
}

type flight struct {
	wg  sync.WaitGroup
	val int64
}

// Singleflight：同 key 并发请求共享同一个 *flight 并等待结果
type Group struct {
	mu sync.Mutex
	m  map[string]*flight
}

func (g *Group) Do(key string, fn func() int64) int64 {
	g.mu.Lock()
	if g.m == nil {
		g.m = make(map[string]*flight)
	}
	if c, ok := g.m[key]; ok {
		g.mu.Unlock()
		c.wg.Wait()
		return c.val
	}
	c := &flight{}
	c.wg.Add(1)
	g.m[key] = c
	g.mu.Unlock()

	c.val = fn()
	c.wg.Done()

	g.mu.Lock()
	delete(g.m, key)
	g.mu.Unlock()
	return c.val
}
`,
		Hints: [2]string{
			"Ring 用定长数组 buf [1024]uint64 加递增下标 head/tail：满判断 tail-head >= 1024，索引直接 buf[idx & 1023]。",
			"Singleflight 用 map[string]*flight（含 sync.WaitGroup 和 val）：查到已有 flight 就解锁并 wg.Wait()；否则创建并执行 fn() 后 delete。",
		},
		Harness: `package defense

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestDefense(t *testing.T) {
	// 1. Ring correctness & wrap-around check
	r := NewRing()
	for round := 0; round < 3; round++ {
		for i := uint64(0); i < 1024; i++ {
			if !r.Push(i + uint64(round)*10000) {
				t.Fatalf("@FAIL Ring Push 在第 %d 项失败", i)
			}
		}
		if r.Push(999) {
			t.Fatalf("@FAIL 满队列（1024）不应继续 Push 成功")
		}
		for i := uint64(0); i < 1024; i++ {
			v, ok := r.Pop()
			want := i + uint64(round)*10000
			if !ok || v != want {
				t.Fatalf("@FAIL Ring Pop = (%d,%v), want (%d,true)", v, ok, want)
			}
		}
		if _, ok := r.Pop(); ok {
			t.Fatalf("@FAIL 空队列不应 Pop 成功")
		}
	}

	// 2. Singleflight thundering-herd check: 64 concurrent callers -> MUST execute fn EXACTLY ONCE!
	var g Group
	var calls atomic.Int64
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			v := g.Do("boss-shield", func() int64 {
				calls.Add(1)
				time.Sleep(15 * time.Millisecond)
				return 4242
			})
			if v != 4242 {
				t.Errorf("@FAIL Do 返回 %d, want 4242", v)
			}
		}()
	}
	close(start)
	wg.Wait()
	fmt.Printf("@METRIC upstream_calls=%d\n", calls.Load())
	if calls.Load() != 1 {
		t.Fatalf("@FAIL 惊群击穿！64 个并发同 Key 请求触发了 %d 次上游计算（目标 = 1 次）", calls.Load())
	}
}

var sinkPop uint64

func BenchmarkDefense(b *testing.B) {
	r := NewRing()
	for i := uint64(0); i < 512; i++ {
		r.Push(i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Push(uint64(i))
		v, _ := r.Pop()
		sinkPop = v
	}
}
`,
	}
}
