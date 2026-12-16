package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"strconv"
	"strings"
	"time"
)

// Terrain is read from left to right. The player starts on tile zero.
// ~ water, * strawberry, . grass. The last tile is the destination.
type outing struct {
	name, terrain, task, lesson, seed, hint, solution string
	skill                                             string
}

var outings = []outing{
	{"第一颗草莓", "..*", "带小链走到草莓旁。", "代码就是写给小链的指令。walk 是游戏提供的 Go 函数，意思是往前走。括号里写 2，小链就走两格。", "walk(1)", "也可以把 walk(1) 写两行，看看是不是停在同一格。", "walk(2)", ""},
	{"多走几步", "....*", "走到第四格，吃到草莓。", "括号里的数字叫参数。换成 4 就走四步，切到自己写还可以点路面添加指令。", "walk(2)", "从小链脚下的 0 开始数。walk(2) 写两行，和walk(4) 写一行，落点相同。", "walk(4)", ""},
	{"扑通！", "..~*", "越过蓝色水坑，落到草莓上。", "jump() 会越过一格，落到再下一格。括号里留空就好。先试试一直走会发生什么。", "walk(1)\nwalk(1)", "第一行走到水边，第二行起跳。jump() 一次前进两格。", "walk(1)\njump()", "jump"},
	{"草莓不要漏", " .*~..*", "把两颗草莓都吃掉，在终点停下。", "每次运行都从左边重新出发。小链只吃脚下的草莓，跳过它就会漏掉。", "walk(1)\njump()\nwalk(1)", "先走到第 1 格，越过第 2 格的水，再数数还剩几格。", "walk(1)\njump()\nwalk(2)", ""},
	{"给小链起个名字", "..*", "让小链说一句你写的话，再去吃草莓。", "fmt.Println 来自 Go 标准库，和 walk 一样，把材料放进括号就能调用。在岛上，说的话会出现在头顶。双引号里的文字可以随便改。", "fmt.Println(23)\nwalk(2)", "给双引号里的文字换个名字，下一行 walk(2) 会出发。引号要用英文的双引号。", "fmt.Println(\"Peach\")\nwalk(2)", "say"},
	{"谁来算步数", "..*..*", "让小链先算出总步数，说出 5 再出发。", "有引号时会原样读出「2 + 3」。去掉引号，Go 就会帮你算出结果。走也能接收算式。", "fmt.Println(\"2 + 3\")\nwalk(2 + 3)", "试着给 2 + 3 加上双引号，听听小链说的是算式还是得数。", "fmt.Println(2 + 3)\nwalk(2 + 3)", "five"},
	{"给数字贴标签", "...*", "用一个名字记住步数，带小链走到第三格。", "steps := 3 就是把 3 存进名叫「steps」的口袋。改第一行，观察说出和走出的数字怎样一起变。", "steps := 1\nfmt.Println(steps)\nwalk(steps)", "后面两行遇见「steps」时，都会取出新的数。", "steps := 3\nfmt.Println(steps)\nwalk(steps)", "var"},
	{"路上加一", "..*..*", "先走两步，再把步数增加一，走到第二颗草莓。", ":= 第一次给数字起名。之后用 = 更新它。先算等号右边，再把结果放回左边。", "steps := 2\nwalk(steps)\nsteps = steps + 0\nwalk(steps)", "看第三行，+ 1 把步数从 2 变成 3。第一次走 2 格，第二次走 3 格。", "steps := 2\nwalk(steps)\nsteps = steps + 1\nwalk(steps)", "change"},
	{"弹跳练习", " .~*~*~*", "用一次循环跳过三处水坑。", "for range 2 表示把大括号里的动作重复两次。换一个数字，小链就能多跳一次。", "for range 2 {\n    jump()\n}", "只改 range 之后的数字。每跳一次前进两格，一共要跳几次？", "for range 3 {\n    jump()\n}", "loop"},
	{"一走一跳", ".*~**~*", "把走、跳两个动作放进循环，收集四颗草莓。", "循环能重复一整段动作。看第 1 到 3 格的路，它和第 4 到 6 格一样。", "for range 2 {\n    walk(1)\n    walk(1)\n}", "先 walk(1)，再 jump()。每轮都会走一格再跳两格。", "for range 2 {\n    walk(1)\n    jump()\n}", "loop"},
	{"水边侦察兵", "..~*.*", "让小链自己判断，前面有水就跳，否则走。", "waterAhead() 会回答是或否。if 后面为真时执行第一对大括号里的动作，否则执行 else 后面的动作。", "for range 4 {\n    if waterAhead() {\n        walk(1)\n    } else {\n        walk(1)\n    }\n}", "前方有水就 jump()，没有水就 walk(1)。", "for range 4 {\n    if waterAhead() {\n        jump()\n    } else {\n        walk(1)\n    }\n}", "if"},
	{"小小领航员", ".~**~**", "让小链穿过两片水面，收齐草莓，最后报出数量。", "berryCount() 能读取已经吃到的颗数。把它交给 fmt.Println，小链就会说出当前的收获。", "for range 2 {\n    jump()\n    walk(1)\n}\nfmt.Println(0)", "最后一行先运行 berryCount()，再把结果交给 fmt.Println。循环结束再数才不会漏掉。", "for range 2 {\n    jump()\n    walk(1)\n}\nfmt.Println(berryCount())", "count"},
}

func init() {
	for i := range outings {
		outings[i].terrain = strings.TrimSpace(outings[i].terrain)
	}
}

type step struct {
	line, from, to, berries int
	kind, action, speech    string
}
type trip struct {
	steps   []step
	problem string
	line    int
}
type trail struct {
	interval             time.Duration
	code, last, feedback string
	run                  trip
	start                time.Time
	index                int
	hint, playing, won   bool
	version              int
}
type runner struct {
	trip
	level                      outing
	vars                       map[string]int
	pos, berries, line, budget int
	used                       map[string]bool
	fs                         *token.FileSet
	voice                      string
}

func (r *runner) fail(s string) {
	if r.problem == "" {
		r.problem = s
		r.trip.line = r.line
	}
}
func (r *runner) add(k string, to int, s string) {
	if len(r.steps) >= 60 {
		r.fail("指令太长了。我们先让小链做 60 个动作以内的小程序。")
		return
	}
	r.steps = append(r.steps, step{r.line, r.pos, to, r.berries, k, s, r.voice})
	r.pos = to
}
func (r *runner) number(x ast.Expr) int {
	if r.problem != "" {
		return 0
	}
	v := 0
	switch e := x.(type) {
	case *ast.BasicLit:
		n, err := strconv.Atoi(e.Value)
		if err != nil || e.Kind != token.INT || len(e.Value) > 1 && e.Value[0] == '0' {
			r.fail("走路需要一个整数。试试walk(2)，数字外面不用加引号。")
			return 0
		}
		v = n
	case *ast.ParenExpr:
		return r.number(e.X)
	case *ast.Ident:
		n, ok := r.vars[e.Name]
		if !ok {
			r.fail("我还不认识「" + e.Name + "」。给数字起名字用 :=，说文字要用双引号。")
			return 0
		}
		r.used["read"] = true
		v = n
	case *ast.BinaryExpr:
		a, b := r.number(e.X), r.number(e.Y)
		switch e.Op {
		case token.ADD:
			v = a + b
		case token.SUB:
			v = a - b
		case token.MUL:
			v = a * b
		case token.QUO, token.REM:
			if b == 0 {
				r.fail("不能除以 0。把右边换成大于 0 的数字。")
				return 0
			}
			v = a / b
			if e.Op == token.REM {
				v = a % b
			}
		default:
			r.fail("这里可以用 +、-、*、/ 和 % 来计算。")
		}
	case *ast.CallExpr:
		if name(e.Fun) == "berryCount" && len(e.Args) == 0 {
			return r.berries
		}
		r.fail("这里需要一个数字。试试 2 或berryCount()。")
	default:
		r.fail("这里需要步数，比如 2 或 1 + 1。")
	}
	if v > 999 || v < -999 {
		r.fail("小岛上的数字请控制在 -999 到 999 之间。")
		return 0
	}
	return v
}
func name(x ast.Expr) string {
	if id, ok := x.(*ast.Ident); ok {
		return id.Name
	}
	if e, ok := x.(*ast.SelectorExpr); ok {
		return name(e.X) + "." + e.Sel.Name
	}
	return ""
}
func (r *runner) move(jump bool) {
	d, k, s := 1, "walk", "前进一步"
	if jump {
		d, k, s = 2, "jump", "跳过一格"
		r.used["jump"] = true
	}
	next := r.pos + d
	if next >= len(r.level.terrain) {
		r.fail("到终点啦，后面没有路了。少走几步，或者删掉多余的一行。")
		return
	}
	if r.level.terrain[next] == '~' {
		r.add("splash", next, "扑通，落水了")
		r.fail("落点是水坑。停在水前一格，写jump() 就能跨过去。")
		return
	}
	if r.level.terrain[next] == '*' {
		r.berries++
		s += "，吃到草莓！"
	}
	r.add(k, next, s)
}
func (r *runner) call(c *ast.CallExpr) {
	switch name(c.Fun) {
	case "walk":
		if len(c.Args) != 1 {
			r.fail("告诉我走几格，比如walk(1)。")
			return
		}
		n := r.number(c.Args[0])
		if n <= 0 || n > 9 {
			r.fail("步数请写 1 到 9 的整数。")
			return
		}
		if _, ok := c.Args[0].(*ast.Ident); ok {
			r.used["var"] = true
		}
		for range n {
			if r.problem != "" {
				return
			}
			r.move(false)
		}
	case "jump":
		if len(c.Args) != 0 {
			r.fail("jump() 固定跨过一格，括号里留空。")
			return
		}
		r.move(true)
	case "fmt.Println":
		if len(c.Args) != 1 {
			r.fail("在括号里放一句话，比如 fmt.Println(\"Hi!\")。")
			return
		}
		x := c.Args[0]
		s := ""
		if lit, ok := x.(*ast.BasicLit); ok && lit.Kind == token.STRING {
			s, _ = strconv.Unquote(lit.Value)
			if strings.TrimSpace(s) != "" && r.pos == 0 {
				r.used["say"] = true
			}
		} else {
			n := r.number(x)
			s = strconv.Itoa(n)
			if n == 5 && r.pos == 0 {
				r.used["five"] = true
			}
			if n == r.berries && r.pos == len(r.level.terrain)-1 {
				r.used["count"] = true
			}
		}
		if r.problem != "" {
			return
		}
		r.voice = s
		r.add("say", r.pos, "说出「"+s+"」")
	default:
		r.fail("我还不会这条指令。试试walk(1)、jump() 或 fmt.Println(\"你好\")。")
	}
}
func (r *runner) block(stmts []ast.Stmt) {
	for _, stmt := range stmts {
		if r.problem != "" {
			return
		}
		r.budget--
		r.line = r.fs.PositionFor(stmt.Pos(), false).Line - 2
		if r.budget < 0 {
			r.fail("重复的次数太多了，先把循环次数调小。")
			return
		}
		switch s := stmt.(type) {
		case *ast.ExprStmt:
			c, ok := s.X.(*ast.CallExpr)
			if !ok {
				r.fail("动作名后面还要写一对括号。比如jump()。")
				return
			}
			r.call(c)
		case *ast.AssignStmt:
			if len(s.Lhs) != 1 || len(s.Rhs) != 1 || s.Tok != token.DEFINE && s.Tok != token.ASSIGN {
				r.fail("先试着一行只存一个数，比如steps := 2。")
				return
			}
			id, ok := s.Lhs[0].(*ast.Ident)
			if !ok || id.Name == "_" {
				r.fail("先给数字起个名字，比如步数。")
				return
			}
			_, exists := r.vars[id.Name]
			if s.Tok == token.DEFINE && exists {
				r.fail("这个名字已经有了，更新时用 =，去掉冒号。")
				return
			}
			if s.Tok == token.ASSIGN && !exists {
				r.fail("第一次用这个名字，要写 := 。")
				return
			}
			v := r.number(s.Rhs[0])
			if r.problem != "" {
				return
			}
			if exists && v == r.vars[id.Name]+1 {
				r.used["change"] = true
			}
			r.vars[id.Name] = v
			r.add("store", r.pos, fmt.Sprintf("%s 里现在是 %d", id.Name, v))
		case *ast.RangeStmt:
			if s.Key != nil {
				r.fail("这次只需要写 for range 2 { … }。")
				return
			}
			n := r.number(s.X)
			if n < 1 || n > 9 {
				r.fail("岛上一次可以重复 1 到 9 次。")
				return
			}
			if n > 1 {
				r.used["loop"] = true
			}
			for range n {
				r.block(s.Body.List)
				if r.problem != "" {
					return
				}
			}
		case *ast.IfStmt:
			c, ok := s.Cond.(*ast.CallExpr)
			if !ok || name(c.Fun) != "waterAhead" || len(c.Args) != 0 || s.Init != nil {
				r.fail("试试这样问：if waterAhead() { jump() }")
				return
			}
			r.used["if"] = true
			if r.pos+1 < len(r.level.terrain) && r.level.terrain[r.pos+1] == '~' {
				r.add("check", r.pos, "前面有水，要跳")
				r.block(s.Body.List)
			} else {
				r.add("check", r.pos, "前面是草地")
				if b, ok := s.Else.(*ast.BlockStmt); ok {
					r.block(b.List)
				} else if s.Else != nil {
					r.fail("else 后面需要用 { } 包住动作。")
				}
			}
		default:
			r.fail("这条语句小链还不会。先用下方的动作，或者看一眼提示。")
		}
	}
}
func play(level outing, src string) trip {
	if len(src) > 2048 {
		return trip{problem: "程序太长了，先试试短一点的指令。"}
	}
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "trail.go", "package main\nfunc main(){\n"+src+"\n}", 0)
	if err != nil || len(f.Decls) != 1 {
		line := 1
		if l, ok := err.(scanner.ErrorList); ok && len(l) > 0 {
			line = max(1, min(strings.Count(src, "\n")+1, l[0].Pos.Line-2))
		}
		msg := "指令还没写完整。检查括号有没有配对，每个动作单独写一行。"
		if strings.ContainsAny(src, "（）：“”") {
			msg = "把中文括号或引号换成英文半角。也可以点动作按钮，让我来写。"
		}
		return trip{problem: msg, line: line}
	}
	r := runner{fs: fs, level: level, budget: 100, vars: map[string]int{}, used: map[string]bool{}}
	r.block(f.Decls[0].(*ast.FuncDecl).Body.List)
	if r.problem != "" {
		return r.trip
	}
	goal := len(level.terrain) - 1
	switch {
	case len(r.steps) == 0:
		r.fail("先点一块草地，或点「走一步」写下第一条指令。")
	case r.pos < goal:
		r.fail(fmt.Sprintf("我停在第 %d 格，离终点还差 %d 格。", r.pos, goal-r.pos))
	case r.berries < strings.Count(level.terrain, "*"):
		r.fail("有草莓被跳过去了。让小链的脚落在草莓那一格。")
	case (level.skill == "say" || level.skill == "five" || level.skill == "count") && !r.used[level.skill]:
		if level.skill == "say" {
			r.fail("试着把「Hi」换成你自己的话，再带我出发。")
		} else {
			r.fail(level.hint)
		}
	}
	return r.trip
}
