package main

import (
	"arcchain/internal/lesson"
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed courses/islands.txt
var islandData string

type mission struct {
	op, terrain, story string
}

var missions []mission
var verbs = map[string]string{
	"fmt.Println": "把消息送到声控门", "walk": "前进指定格数", "bridge": "架设木板", "light": "点亮灯塔", "deposit": "存入金库", "pay": "交付金币", "swap": "交换货箱", "gate": "开启闸门", "guard": "决定是否放行", "steer": "拨动道岔", "pack": "按顺序装车", "lift": "升降货梯", "audit": "查验凭证", "stack": "设定塔高", "charge": "给能量塔充能", "link": "接通父链", "locate": "定位断点", "plant": "种下哈希叶子", "merge": "合并叶子", "root": "重建树根", "spend": "更新凭证", "publish": "发布消息", "mine": "指定开采编号", "scan": "读取矿石", "relay": "传送信号", "switchChain": "切换分支", "reorg": "重排区块",
}

func init() {
	for _, s := range strings.Split(islandData, "\n") {
		s = strings.TrimSpace(s)
		if s == "" || s[0] == '#' {
			continue
		}
		fields := strings.SplitN(s, " ", 3)
		if len(fields) != 3 || verbs[fields[0]] == "" {
			panic(s)
		}
		missions = append(missions, mission{fields[0], fields[1], fields[2]})
	}
	if len(missions) != len(runs) {
		panic(fmt.Sprintf("地图 %d / %d", len(missions), len(runs)))
	}
}
func (m mission) route() string {
	if m.op == "walk" {
		return ""
	}
	var b strings.Builder
	for i := 1; i < len(m.terrain); {
		if m.terrain[i] == '~' {
			b.WriteString("\njump()")
			i += 2
			continue
		}
		start := i
		for i < len(m.terrain) && m.terrain[i] != '~' {
			i++
		}
		fmt.Fprintf(&b, "\nwalk(%d)", i-start)
	}
	return b.String()
}
func script(i, option int) string {
	m := missions[i]
	l := cards[i]
	code := strings.Replace(l.Lines(l.Options[option]), "fmt.Println(", m.op+"(", 1)
	if option == 0 {
		code = strings.Replace(code, "for i, v := range", "for _, v := range", 1)
		code = strings.Replace(code, "pub, priv :=", "pub, _ :=", 1)
	}
	return code + m.route()
}
func firstDiff(a, b string) int {
	x, y := strings.Split(a, "\n"), strings.Split(b, "\n")
	for i := range min(len(x), len(y)) {
		if strings.TrimSpace(x[i]) != strings.TrimSpace(y[i]) {
			return i
		}
	}
	return 0
}

type event struct {
	line      int
	op, value string
}

func (m mission) compiled(i, j int) (out []event) {
	for k, line := range strings.Split(script(i, j), "\n") {
		s := strings.TrimSpace(line)
		if strings.HasPrefix(s, m.op+"(") {
			out = append(out, event{k + 1, m.op, runs[i][j]()})
		} else if strings.HasPrefix(s, "walk(") {
			out = append(out, event{k + 1, "walk", strings.TrimSuffix(s[5:], ")")})
		} else if s == "jump()" {
			out = append(out, event{k + 1, "jump", ""})
		}
	}
	return
}

// Generated only for the learner's explicit local Go run. The helper calls
// record actions, never accepting code or executable paths from the trace.
func (m mission) program(body string) string {
	code := lesson.Program(body)
	code = strings.Replace(code, "import (", "import (\n\"runtime\"\n", 1)
	if !strings.Contains(code, "\"fmt\"") {
		code = strings.Replace(code, "import (", "import (\n\"fmt\"\n", 1)
	}
	code = strings.Replace(code, "func main(){\n", "func main(){\n//line island.go:1\n", 1)
	code += fmt.Sprintf("\nconst _terrain = %q\n", m.terrain)
	code += `
var _pos, _picked int
func _stride(n int){
 _pos+=n
 if _pos>=0 && _pos<len(_terrain) && _terrain[_pos]=='*'{_picked++}
}
func walk(n int){
 _,_,line,_:=runtime.Caller(1)
 fmt.Println("@step",line,"walk",n)
 if n>0&&n<=99{ for k:=0;k<n;k++{_stride(1)} }
}
func jump(){
 _,_,line,_:=runtime.Caller(1)
 fmt.Println("@step",line,"jump")
 _stride(2)
}
func berryCount() int{return _picked}
func waterAhead() bool{return _pos+1<len(_terrain)&&_terrain[_pos+1]=='~'}
`
	if m.op != "walk" && m.op != "fmt.Println" && m.op != "" {
		code += "\nfunc " + m.op + "(v ...any){ _,_,line,_:=runtime.Caller(1); fmt.Print(\"@step \",line,\" " + m.op + " \"); fmt.Println(v...) }\n"
	}
	return code
}
func (m mission) parse(s string) ([]event, error) {
	var out []event
	for _, line := range strings.Split(strings.TrimSpace(strings.ReplaceAll(s, "\r", "")), "\n") {
		if strings.HasPrefix(line, "@step ") {
			parts := strings.SplitN(line, " ", 4)
			if len(parts) < 3 {
				return nil, fmt.Errorf("动作记录不完整")
			}
			n, _ := strconv.Atoi(parts[1])
			val := ""
			if len(parts) == 4 {
				val = parts[3]
			}
			out = append(out, event{n, parts[2], val})
		} else if strings.HasPrefix(line, "# ") || strings.Contains(line, "exit status") || strings.Contains(line, "超时") || strings.Contains(line, "PATH") || strings.HasPrefix(line, "panic:") {
			return nil, fmt.Errorf("%s", s)
		} else if line != "" {
			out = append(out, event{1, "fmt.Println", line})
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("没有发出动作。检查最后一行有没有调用 %s。", m.op)
	}
	return out, nil
}

type device struct {
	value         string
	active, ready bool
	level, total  int
	parts         []string
}

func digits(s string) int      { v, _ := strconv.Atoi(s); return max(-999, min(v, 999)) }
func tokens(s string) []string { return strings.Fields(strings.Trim(s, "[]")) }
func (m mission) state(value, target string) device {
	d := device{active: true, ready: value == target, value: value, level: digits(value), total: digits(target), parts: tokens(value)}
	switch m.op {
	case "light":
		if fields := tokens(value); len(fields) > 0 {
			d.level = digits(fields[len(fields)-1])
		}
		goal := tokens(target)
		d.total = digits(goal[len(goal)-1])
	case "pack", "swap", "reorg", "spend", "audit":
		d.level = 0
		goal := tokens(target)
		d.total = len(goal)
		for j, x := range goal {
			if j >= len(d.parts) || d.parts[j] != x {
				break
			}
			d.level++
		}
	case "gate", "guard", "plant", "merge", "link", "switchChain":
		d.level = 0
		if strings.HasSuffix(value, "true") {
			d.level = 1
		}
		d.total = 1
	}
	return d
}
func (m mission) simulate(i int, events []event) (trip, []device) {
	var t trip
	var frames []device
	var d device
	target := runs[i][0]()
	pos, fruit := 0, 0
	add := func(line, to int, kind, text, speech string) {
		t.steps = append(t.steps, step{line, pos, to, fruit, kind, text, speech})
		frames = append(frames, d)
		pos = to
	}
	fail := func(line int, s string) { t.line = line; t.problem = s }
	for _, e := range events {
		if len(t.steps) > 80 {
			fail(e.line, "路线太长，先把重复次数减小。")
			break
		}
		if e.op == m.op && m.op != "walk" {
			d = m.state(e.value, target)
			if m.op == "bridge" {
				count := min(strings.Count(m.terrain, "="), max(0, d.level))
				for j := 1; j <= count; j++ {
					d.level = j
					add(e.line, pos, "build", fmt.Sprintf("铺下第 %d 块桥板", j), fmt.Sprint(j))
				}
				d.level = digits(e.value)
			}
			if m.op == "pack" || m.op == "reorg" || m.op == "swap" {
				parts := d.parts
				for k := 0; k < min(len(parts), 6); k++ {
					d.parts = parts[:k+1]
					add(e.line, pos, "pack", "放入第 "+fmt.Sprint(k+1)+" 格", parts[k])
				}
				d.parts = parts
			}
			if m.op == "lift" || m.op == "stack" || m.op == "light" {
				dest := d.level
				for h := 1; h <= min(dest, 8); h++ {
					d.level = h
					add(e.line, pos, "raise", verbs[m.op]+"  "+fmt.Sprint(h), fmt.Sprint(h))
				}
				d.level = dest
			}
			msg := verbs[e.op] + "  ·  " + e.value
			if m.op == "guard" {
				if d.level == 0 {
					msg = "闸门关闭，扣下可疑货物"
				} else {
					msg = "闸门放行，危险货物进入"
				}
			}
			add(e.line, pos, "device", msg, e.value)
			continue
		}
		if e.op == "fmt.Println" {
			add(e.line, pos, "say", "小链说 "+e.value, e.value)
			continue
		}
		if e.op != "walk" && e.op != "jump" {
			fail(e.line, "没有这个动作。")
			break
		}
		count := digits(e.value)
		delta := 1
		if e.op == "jump" {
			count = 1
			delta = 2
		}
		if count <= 0 || count > 99 {
			fail(e.line, "walk 需要正整数步数。")
			break
		}
		for range count {
			next := pos + delta
			if next >= len(m.terrain) {
				fail(e.line, "已经到路尽头，多走了一步。")
				break
			}
			tile := m.terrain[next]
			if tile == '~' || tile == '=' && d.level < strings.Count(m.terrain[:next+1], "=") {
				add(e.line, next, "splash", "脚下没有桥板", "扑通！")
				fail(e.line, "水面还没铺满。"+cards[i].Hint)
				break
			}
			if tile != '.' && tile != '*' && tile != '=' && !d.ready {
				if !d.active {
					fail(e.line, "先在出发前调用 "+m.op+"，让装置动起来。")
					break
				}
				if m.op == "pack" || m.op == "swap" || m.op == "reorg" {
					if strings.Count(m.terrain[:next+1], string(tile)) <= d.level {
						add(e.line, next, "walk", "这一格装对了", "")
						continue
					}
				}
				add(e.line, pos, "blocked", "装置没有就绪", d.value)
				fail(e.line, cards[i].Hint)
				break
			}
			text := "前进一格"
			if delta == 2 {
				text = "跨过水坑"
			}
			if tile == '*' {
				fruit++
				text += "，吃到草莓！"
			}
			add(e.line, next, e.op, text, "")
		}
		if t.problem != "" {
			break
		}
	}
	if t.problem == "" {
		switch {
		case pos != len(m.terrain)-1:
			fail(0, fmt.Sprintf("还差 %d 格到终点。", len(m.terrain)-1-pos))
		case fruit != strings.Count(m.terrain, "*"):
			fail(0, "跳过了草莓，调整落点再试。")
		case m.op != "walk" && !d.ready:
			fail(0, cards[i].Hint)
		}
	}
	return t, frames
}
