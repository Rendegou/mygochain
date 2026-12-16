package govm

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"strconv"
	"strings"
)

type env struct {
	parent *env
	order  []string
	vars   map[string]Value
	consts map[string]bool
}

func newEnv(parent *env) *env {
	return &env{parent: parent, vars: map[string]Value{}, consts: map[string]bool{}}
}

func (e *env) define(name string, val Value, isConst bool) {
	if _, exists := e.vars[name]; !exists {
		e.order = append(e.order, name)
	}
	e.vars[name] = val
	if isConst {
		e.consts[name] = true
	}
}

func (e *env) lookup(name string) (Value, *env, bool) {
	for cur := e; cur != nil; cur = cur.parent {
		if v, ok := cur.vars[name]; ok {
			return v, cur, true
		}
	}
	return NilVal(), nil, false
}

func (e *env) hasLocal(name string) bool {
	_, ok := e.vars[name]
	return ok
}

type flowKind int

const (
	flowNone flowKind = iota
	flowBreak
	flowContinue
	flowReturn
)

type flowSignal struct {
	kind flowKind
	vals []Value
}

type vm struct {
	fs       *token.FileSet
	lineBase int
	structs  map[string]StructDef
	builtins map[string]BuiltinFunc
	hidden   map[string]bool
	root     *env
	steps    int
	maxSteps int
	frames   []Frame
	outputs  []string
	actions  []Action
	prevSnap map[string]string
	errMsg   string
	errLine  int
}

// Run parses and executes learner Go code (allowing top-level statements, type and func declarations)
// and returns a full step-by-step trace.
func Run(src string, opts Options) Result {
	if opts.MaxSteps <= 0 {
		opts.MaxSteps = 600
	}
	v := &vm{
		fs:       token.NewFileSet(),
		structs:  map[string]StructDef{},
		builtins: map[string]BuiltinFunc{},
		hidden:   map[string]bool{},
		root:     newEnv(nil),
		maxSteps: opts.MaxSteps,
		prevSnap: map[string]string{},
	}
	for k, sd := range opts.Structs {
		v.structs[k] = sd
	}
	for k, fn := range opts.Builtins {
		v.builtins[k] = fn
	}
	for k, h := range opts.Hidden {
		v.hidden[k] = h
	}
	// Deterministic global ordering
	gKeys := make([]string, 0, len(opts.Globals))
	for k := range opts.Globals {
		gKeys = append(gKeys, k)
	}
	sortStrings(gKeys)
	for _, k := range gKeys {
		val := opts.Globals[k].Clone()
		v.root.define(k, val, false)
		v.prevSnap[k] = val.Inspect()
	}

	if strings.TrimSpace(src) == "" {
		return Result{
			Vars:    v.exportVars(),
			Error:   "代码区还是空的，先写下或拼出一行 Go 代码再运行。",
			ErrLine: 1,
		}
	}

	if bad := findChinesePunct(src); bad != "" {
		return Result{
			Vars:    v.exportVars(),
			Error:   fmt.Sprintf("检测到中文标点「%s」，请换成英文半角标点（如 () \"\" :=）。", bad),
			ErrLine: findLineOf(src, bad),
		}
	}

	// Allow learners to mix statements with top-level `func` / `type` declarations cleanly.
	topDecls, mainLines, lineMap := splitTopLevel(src)
	var wrapped strings.Builder
	wrapped.WriteString("package main\n")
	wrapped.WriteString(topDecls)
	wrapped.WriteString("func main() {\n")
	wrapped.WriteString(mainLines)
	wrapped.WriteString("\n}\n")

	file, err := parser.ParseFile(v.fs, "lesson.go", wrapped.String(), 0)
	if err != nil {
		line := 1
		if el, ok := err.(scanner.ErrorList); ok && len(el) > 0 {
			wLine := el[0].Pos.Line
			if mapped, ok := lineMap[wLine]; ok {
				line = mapped
			}
		}
		return Result{
			Vars:    v.exportVars(),
			Error:   friendlySyntaxError(err.Error()),
			ErrLine: line,
		}
	}
	v.lineBase = 0

	// Register struct definitions and top-level helper functions first.
	var mainBody *ast.BlockStmt
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			if d.Tok == token.TYPE {
				v.registerTypeDecl(d)
			}
		case *ast.FuncDecl:
			if d.Name.Name == "main" {
				mainBody = d.Body
			} else {
				v.registerFuncDecl(d)
			}
		}
	}
	if v.errMsg != "" {
		return v.finish()
	}
	if mainBody != nil {
		v.execBlock(mainBody.List, v.root, lineMap)
	}
	return v.finish()
}

func (v *vm) finish() Result {
	return Result{
		Frames:  v.frames,
		Outputs: append([]string(nil), v.outputs...),
		Actions: append([]Action(nil), v.actions...),
		Vars:    v.exportVars(),
		Error:   v.errMsg,
		ErrLine: v.errLine,
	}
}

func (v *vm) exportVars() map[string]Value {
	out := make(map[string]Value, len(v.root.vars))
	for k, val := range v.root.vars {
		out[k] = val.Clone()
	}
	return out
}

func (v *vm) fail(line int, msg string) {
	if v.errMsg == "" {
		v.errMsg = msg
		v.errLine = line
	}
}

func (v *vm) snapshot(e *env) []VarSnapshot {
	// Collect root + active inner scopes in stable order, skipping funcs and hidden vars.
	var chain []*env
	for cur := e; cur != nil; cur = cur.parent {
		chain = append(chain, cur)
	}
	seen := map[string]bool{}
	var out []VarSnapshot
	for i := len(chain) - 1; i >= 0; i-- {
		sc := chain[i]
		for _, name := range sc.order {
			if name == "_" || v.hidden[name] || seen[name] {
				continue
			}
			val, _, ok := e.lookup(name)
			if !ok || val.Kind == KindFunc {
				continue
			}
			seen[name] = true
			disp := val.Inspect()
			changed := v.prevSnap[name] != disp
			v.prevSnap[name] = disp
			out = append(out, VarSnapshot{
				Name:    name,
				Type:    val.TypeName(),
				Value:   disp,
				Raw:     val.Clone(),
				Changed: changed,
			})
		}
	}
	return out
}

func (v *vm) record(line int, narration string, act *Action, e *env) {
	if act != nil {
		cp := *act
		cp.Args = make([]Value, len(act.Args))
		for i, a := range act.Args {
			cp.Args[i] = a.Clone()
		}
		v.actions = append(v.actions, cp)
		act = &cp
	}
	v.frames = append(v.frames, Frame{
		Line:      line,
		Narration: narration,
		Action:    act,
		Vars:      v.snapshot(e),
		Outputs:   append([]string(nil), v.outputs...),
	})
}

func (v *vm) srcLine(pos token.Pos, lineMap map[int]int) int {
	wLine := v.fs.PositionFor(pos, false).Line
	if m, ok := lineMap[wLine]; ok {
		return m
	}
	return max(1, wLine-2)
}

func (v *vm) registerTypeDecl(d *ast.GenDecl) {
	for _, spec := range d.Specs {
		ts, ok := spec.(*ast.TypeSpec)
		if !ok {
			continue
		}
		st, ok := ts.Type.(*ast.StructType)
		if !ok {
			continue
		}
		def := StructDef{Name: ts.Name.Name}
		for _, f := range st.Fields.List {
			tn := typeExprName(f.Type)
			for _, name := range f.Names {
				def.Fields = append(def.Fields, FieldDef{Name: name.Name, Type: tn})
			}
		}
		v.structs[def.Name] = def
	}
}

func (v *vm) registerFuncDecl(d *ast.FuncDecl) {
	params := extractParams(d.Type)
	v.root.define(d.Name.Name, Value{
		Kind: KindFunc,
		Fn:   &FuncVal{Name: d.Name.Name, Params: params, Body: d.Body, Closure: v.root},
	}, true)
}

func extractParams(ft *ast.FuncType) []string {
	var params []string
	if ft.Params == nil {
		return params
	}
	for _, f := range ft.Params.List {
		for _, n := range f.Names {
			params = append(params, n.Name)
		}
	}
	return params
}

func (v *vm) execBlock(stmts []ast.Stmt, e *env, lineMap map[int]int) flowSignal {
	for _, stmt := range stmts {
		if v.errMsg != "" {
			return flowSignal{}
		}
		sig := v.execStmt(stmt, e, lineMap)
		if sig.kind != flowNone {
			return sig
		}
	}
	return flowSignal{}
}

func (v *vm) execStmt(stmt ast.Stmt, e *env, lineMap map[int]int) flowSignal {
	v.steps++
	line := v.srcLine(stmt.Pos(), lineMap)
	if v.steps > v.maxSteps {
		v.fail(line, "执行步数太多了，检查循环条件有没有结束出口。")
		return flowSignal{}
	}

	switch s := stmt.(type) {
	case *ast.EmptyStmt:
		return flowSignal{}

	case *ast.BlockStmt:
		return v.execBlock(s.List, newEnv(e), lineMap)

	case *ast.DeclStmt:
		gd, ok := s.Decl.(*ast.GenDecl)
		if !ok {
			v.fail(line, "暂不支持这类声明语句。")
			return flowSignal{}
		}
		if gd.Tok == token.TYPE {
			v.registerTypeDecl(gd)
			v.record(line, "定义了新的结构体图纸", nil, e)
			return flowSignal{}
		}
		isConst := gd.Tok == token.CONST
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			tn := typeExprName(vs.Type)
			var names []string
			for i, id := range vs.Names {
				var val Value
				if i < len(vs.Values) {
					val = v.evalExpr(vs.Values[i], e, lineMap)
				} else {
					val = zeroForType(tn, v.structs)
				}
				if v.errMsg != "" {
					return flowSignal{}
				}
				e.define(id.Name, val, isConst)
				names = append(names, fmt.Sprintf("%s = %s", id.Name, val.Inspect()))
			}
			prefix := "声明变量 "
			if isConst {
				prefix = "锁定常量 "
			}
			v.record(line, prefix+strings.Join(names, "，"), nil, e)
		}

	case *ast.AssignStmt:
		v.execAssign(s, e, line, lineMap)

	case *ast.IncDecStmt:
		delta := 1
		verb := "加 1"
		if s.Tok == token.DEC {
			delta = -1
			verb = "减 1"
		}
		cur := v.evalExpr(s.X, e, lineMap)
		if v.errMsg != "" {
			return flowSignal{}
		}
		if cur.Kind != KindInt {
			v.fail(line, "++ 和 -- 只能用在整数上。")
			return flowSignal{}
		}
		next := IntVal(cur.Int + delta)
		v.assignTarget(s.X, next, e, line, lineMap)
		if v.errMsg == "" {
			v.record(line, fmt.Sprintf("%s %s，变成 %d", exprLabel(s.X), verb, next.Int), nil, e)
		}

	case *ast.ExprStmt:
		val, act, narr := v.evalCallOrExpr(s.X, e, line, lineMap)
		_ = val
		if v.errMsg == "" {
			if narr == "" {
				narr = "执行表达式"
			}
			v.record(line, narr, act, e)
		}

	case *ast.IfStmt:
		scope := newEnv(e)
		if s.Init != nil {
			v.execStmt(s.Init, scope, lineMap)
			if v.errMsg != "" {
				return flowSignal{}
			}
		}
		cond := v.evalExpr(s.Cond, scope, lineMap)
		if v.errMsg != "" {
			return flowSignal{}
		}
		if cond.Kind != KindBool {
			v.fail(line, "if 后面的条件必须算出 true 或 false。")
			return flowSignal{}
		}
		if cond.Bool {
			v.record(line, "条件成立（true），进入 if 分支", nil, scope)
			return v.execBlock(s.Body.List, newEnv(scope), lineMap)
		}
		if s.Else != nil {
			v.record(line, "条件不成立（false），进入 else 分支", nil, scope)
			return v.execStmt(s.Else, scope, lineMap)
		}
		v.record(line, "条件不成立（false），跳过 if 块", nil, scope)

	case *ast.ForStmt:
		scope := newEnv(e)
		if s.Init != nil {
			v.execStmt(s.Init, scope, lineMap)
			if v.errMsg != "" {
				return flowSignal{}
			}
		}
		for {
			v.steps++
			if v.steps > v.maxSteps {
				v.fail(line, "执行步数太多了，检查循环条件有没有结束出口。")
				return flowSignal{}
			}
			if v.errMsg != "" {
				return flowSignal{}
			}
			if s.Cond != nil {
				cond := v.evalExpr(s.Cond, scope, lineMap)
				if v.errMsg != "" {
					return flowSignal{}
				}
				if cond.Kind != KindBool {
					v.fail(line, "for 循环条件必须算出 true 或 false。")
					return flowSignal{}
				}
				if !cond.Bool {
					v.record(line, "循环条件不再满足，结束循环", nil, scope)
					break
				}
			}
			sig := v.execBlock(s.Body.List, newEnv(scope), lineMap)
			if sig.kind == flowReturn {
				return sig
			}
			if sig.kind == flowBreak {
				v.record(line, "遇到 break，立即离开循环", nil, scope)
				break
			}
			if s.Post != nil {
				v.execStmt(s.Post, scope, lineMap)
			}
		}

	case *ast.RangeStmt:
		target := v.evalExpr(s.X, e, lineMap)
		if v.errMsg != "" {
			return flowSignal{}
		}
		var keys, vals []Value
		switch target.Kind {
		case KindInt:
			if target.Int < 0 || target.Int > 100 {
				v.fail(line, "for range 重复次数请控制在 0 到 100 之间。")
				return flowSignal{}
			}
			for i := 0; i < target.Int; i++ {
				keys = append(keys, IntVal(i))
				vals = append(vals, IntVal(i))
			}
		case KindSlice:
			for i, item := range target.Slice {
				keys = append(keys, IntVal(i))
				vals = append(vals, item.Clone())
			}
		case KindMap:
			mkeys := make([]string, 0, len(target.Map))
			for k := range target.Map {
				mkeys = append(mkeys, k)
			}
			sortStrings(mkeys)
			for _, k := range mkeys {
				keys = append(keys, StringVal(k))
				vals = append(vals, target.Map[k].Clone())
			}
		default:
			v.fail(line, "for range 可以遍历整数次数、切片或 map。")
			return flowSignal{}
		}
		for i := range keys {
			iterScope := newEnv(e)
			if id, ok := s.Key.(*ast.Ident); ok && id.Name != "_" {
				iterScope.define(id.Name, keys[i], false)
			}
			if id, ok := s.Value.(*ast.Ident); ok && id.Name != "_" {
				iterScope.define(id.Name, vals[i], false)
			}
			v.record(line, fmt.Sprintf("进入第 %d 轮遍历", i+1), nil, iterScope)
			sig := v.execBlock(s.Body.List, iterScope, lineMap)
			if sig.kind == flowReturn {
				return sig
			}
			if sig.kind == flowBreak {
				v.record(line, "遇到 break，提前结束遍历", nil, iterScope)
				break
			}
		}

	case *ast.BranchStmt:
		if s.Tok == token.BREAK {
			return flowSignal{kind: flowBreak}
		}
		if s.Tok == token.CONTINUE {
			return flowSignal{kind: flowContinue}
		}

	case *ast.ReturnStmt:
		vals := make([]Value, 0, len(s.Results))
		for _, rx := range s.Results {
			vals = append(vals, v.evalExpr(rx, e, lineMap))
			if v.errMsg != "" {
				return flowSignal{}
			}
		}
		return flowSignal{kind: flowReturn, vals: vals}

	default:
		v.fail(line, "暂不支持这条 Go 语法，试试变量、if、for、切片、map 或函数。")
	}
	return flowSignal{}
}

func (v *vm) execAssign(s *ast.AssignStmt, e *env, line int, lineMap map[int]int) {
	// Compound assignments: +=, -=, *=, /=, %=
	if s.Tok != token.DEFINE && s.Tok != token.ASSIGN {
		if len(s.Lhs) != 1 || len(s.Rhs) != 1 {
			v.fail(line, "复合赋值一次只能操作一个变量。")
			return
		}
		left := v.evalExpr(s.Lhs[0], e, lineMap)
		right := v.evalExpr(s.Rhs[0], e, lineMap)
		if v.errMsg != "" {
			return
		}
		opMap := map[token.Token]token.Token{
			token.ADD_ASSIGN: token.ADD,
			token.SUB_ASSIGN: token.SUB,
			token.MUL_ASSIGN: token.MUL,
			token.QUO_ASSIGN: token.QUO,
			token.REM_ASSIGN: token.REM,
		}
		res := v.evalBinary(opMap[s.Tok], left, right, line)
		if v.errMsg != "" {
			return
		}
		v.assignTarget(s.Lhs[0], res, e, line, lineMap)
		if v.errMsg == "" {
			v.record(line, fmt.Sprintf("更新 %s 为 %s", exprLabel(s.Lhs[0]), res.Inspect()), nil, e)
		}
		return
	}

	// Evaluate all RHS expressions first (supports swap `a, b = b, a` and comma-ok `v, ok := m[k]`).
	var rhsVals []Value
	if len(s.Rhs) == 1 && len(s.Lhs) == 2 {
		// Check map lookup comma-ok or multi-return call
		if idx, ok := s.Rhs[0].(*ast.IndexExpr); ok {
			val, found := v.evalMapLookup(idx, e, line, lineMap)
			if v.errMsg != "" {
				return
			}
			rhsVals = []Value{val, BoolVal(found)}
		} else if call, ok := s.Rhs[0].(*ast.CallExpr); ok {
			rhsVals = v.evalMultiCall(call, e, line, lineMap)
			if v.errMsg != "" {
				return
			}
		}
	}
	if rhsVals == nil {
		if len(s.Lhs) != len(s.Rhs) {
			v.fail(line, fmt.Sprintf("等号左边有 %d 个位置，右边有 %d 个值，数量不匹配。", len(s.Lhs), len(s.Rhs)))
			return
		}
		rhsVals = make([]Value, len(s.Rhs))
		for i, rx := range s.Rhs {
			rhsVals[i] = v.evalExpr(rx, e, lineMap)
			if v.errMsg != "" {
				return
			}
		}
	}

	var notes []string
	if s.Tok == token.DEFINE {
		newCount := 0
		for i, lx := range s.Lhs {
			id, ok := lx.(*ast.Ident)
			if !ok {
				v.fail(line, ":= 左边必须是新变量名。")
				return
			}
			if id.Name == "_" {
				continue
			}
			if !e.hasLocal(id.Name) {
				newCount++
			}
			e.define(id.Name, rhsVals[i].Clone(), false)
			notes = append(notes, fmt.Sprintf("%s = %s", id.Name, rhsVals[i].Inspect()))
		}
		if newCount == 0 {
			v.fail(line, "左边的变量已经存在了，更新已有变量请用 =，去掉冒号。")
			return
		}
		v.record(line, "创建并存入 "+strings.Join(notes, "，"), nil, e)
		return
	}

	for i, lx := range s.Lhs {
		if id, ok := lx.(*ast.Ident); ok && id.Name == "_" {
			continue
		}
		v.assignTarget(lx, rhsVals[i].Clone(), e, line, lineMap)
		if v.errMsg != "" {
			return
		}
		notes = append(notes, fmt.Sprintf("%s = %s", exprLabel(lx), rhsVals[i].Inspect()))
	}
	v.record(line, "更新 "+strings.Join(notes, "，"), nil, e)
}

func (v *vm) assignTarget(target ast.Expr, val Value, e *env, line int, lineMap map[int]int) {
	switch t := target.(type) {
	case *ast.Ident:
		if t.Name == "_" {
			return
		}
		_, owner, ok := e.lookup(t.Name)
		if !ok {
			v.fail(line, fmt.Sprintf("变量「%s」还没创建，第一次赋值要写 := 。", t.Name))
			return
		}
		if owner.consts[t.Name] {
			v.fail(line, fmt.Sprintf("「%s」是 const 常量，不能重新赋值。", t.Name))
			return
		}
		owner.vars[t.Name] = val

	case *ast.IndexExpr:
		coll := v.evalExpr(t.X, e, lineMap)
		idx := v.evalExpr(t.Index, e, lineMap)
		if v.errMsg != "" {
			return
		}
		switch coll.Kind {
		case KindSlice:
			if idx.Kind != KindInt || idx.Int < 0 || idx.Int >= len(coll.Slice) {
				v.fail(line, fmt.Sprintf("切片下标越界（当前长度 %d，合法下标 0 到 %d）。", len(coll.Slice), max(0, len(coll.Slice)-1)))
				return
			}
			coll.Slice[idx.Int] = val
		case KindMap:
			if idx.Kind != KindString {
				v.fail(line, "map 的键必须是字符串。")
				return
			}
			if coll.Map == nil {
				coll.Map = map[string]Value{}
			}
			coll.Map[idx.Str] = val
		default:
			v.fail(line, "只有切片和 map 支持用 [] 修改元素。")
		}

	case *ast.SelectorExpr:
		obj := v.evalExpr(t.X, e, lineMap)
		if v.errMsg != "" {
			return
		}
		if obj.Kind != KindStruct {
			v.fail(line, "只能修改结构体的字段。")
			return
		}
		if _, ok := obj.FieldVals[t.Sel.Name]; !ok {
			v.fail(line, fmt.Sprintf("结构体 %s 没有字段 %s。", obj.StructName, t.Sel.Name))
			return
		}
		obj.FieldVals[t.Sel.Name] = val

	default:
		v.fail(line, "等号左边无法赋值。")
	}
}

func (v *vm) evalExpr(expr ast.Expr, e *env, lineMap map[int]int) Value {
	if v.errMsg != "" {
		return NilVal()
	}
	line := v.srcLine(expr.Pos(), lineMap)
	switch x := expr.(type) {
	case *ast.BasicLit:
		switch x.Kind {
		case token.INT:
			n, err := strconv.Atoi(x.Value)
			if err != nil {
				v.fail(line, "无法解析整数 "+x.Value)
				return NilVal()
			}
			return IntVal(n)
		case token.STRING:
			s, err := strconv.Unquote(x.Value)
			if err != nil {
				v.fail(line, "字符串引号没有闭合。")
				return NilVal()
			}
			return StringVal(s)
		default:
			v.fail(line, "暂不支持该字面量类型，请使用整数、字符串或布尔值。")
			return NilVal()
		}

	case *ast.Ident:
		switch x.Name {
		case "true":
			return BoolVal(true)
		case "false":
			return BoolVal(false)
		case "nil":
			return NilVal()
		}
		val, _, ok := e.lookup(x.Name)
		if !ok {
			v.fail(line, fmt.Sprintf("还不认识名字「%s」。检查大小写，字符串要加双引号。", x.Name))
			return NilVal()
		}
		return val

	case *ast.ParenExpr:
		return v.evalExpr(x.X, e, lineMap)

	case *ast.UnaryExpr:
		inner := v.evalExpr(x.X, e, lineMap)
		if v.errMsg != "" {
			return NilVal()
		}
		switch x.Op {
		case token.SUB:
			if inner.Kind != KindInt {
				v.fail(line, "负号 - 只能用在数字前面。")
				return NilVal()
			}
			return IntVal(-inner.Int)
		case token.NOT:
			if inner.Kind != KindBool {
				v.fail(line, "取反 ! 只能用在布尔值（true/false）前面。")
				return NilVal()
			}
			return BoolVal(!inner.Bool)
		default:
			v.fail(line, "暂不支持这个一元运算符。")
			return NilVal()
		}

	case *ast.BinaryExpr:
		// Short-circuit && and ||
		if x.Op == token.LAND {
			l := v.evalExpr(x.X, e, lineMap)
			if v.errMsg != "" {
				return NilVal()
			}
			if l.Kind != KindBool {
				v.fail(line, "&& 两边都必须是布尔条件（true 或 false）。")
				return NilVal()
			}
			if !l.Bool {
				return BoolVal(false)
			}
			r := v.evalExpr(x.Y, e, lineMap)
			if r.Kind != KindBool {
				v.fail(line, "&& 两边都必须是布尔条件（true 或 false）。")
				return NilVal()
			}
			return BoolVal(r.Bool)
		}
		if x.Op == token.LOR {
			l := v.evalExpr(x.X, e, lineMap)
			if v.errMsg != "" {
				return NilVal()
			}
			if l.Kind != KindBool {
				v.fail(line, "|| 两边都必须是布尔条件（true 或 false）。")
				return NilVal()
			}
			if l.Bool {
				return BoolVal(true)
			}
			r := v.evalExpr(x.Y, e, lineMap)
			if r.Kind != KindBool {
				v.fail(line, "|| 两边都必须是布尔条件（true 或 false）。")
				return NilVal()
			}
			return BoolVal(r.Bool)
		}
		l := v.evalExpr(x.X, e, lineMap)
		r := v.evalExpr(x.Y, e, lineMap)
		if v.errMsg != "" {
			return NilVal()
		}
		return v.evalBinary(x.Op, l, r, line)

	case *ast.CompositeLit:
		return v.evalComposite(x, e, line, lineMap)

	case *ast.IndexExpr:
		coll := v.evalExpr(x.X, e, lineMap)
		idx := v.evalExpr(x.Index, e, lineMap)
		if v.errMsg != "" {
			return NilVal()
		}
		switch coll.Kind {
		case KindSlice:
			if idx.Kind != KindInt || idx.Int < 0 || idx.Int >= len(coll.Slice) {
				v.fail(line, fmt.Sprintf("切片下标 %s 超出范围（长度 %d，下标从 0 到 %d）。", idx.Display(), len(coll.Slice), max(0, len(coll.Slice)-1)))
				return NilVal()
			}
			return coll.Slice[idx.Int]
		case KindMap:
			if idx.Kind != KindString {
				v.fail(line, "map 查询的键必须是字符串。")
				return NilVal()
			}
			if val, ok := coll.Map[idx.Str]; ok {
				return val
			}
			return zeroForType(coll.ElemType, v.structs)
		default:
			v.fail(line, "只有切片和 map 才能用 [] 读取。")
			return NilVal()
		}

	case *ast.SliceExpr:
		coll := v.evalExpr(x.X, e, lineMap)
		if v.errMsg != "" {
			return NilVal()
		}
		if coll.Kind != KindSlice && coll.Kind != KindString {
			v.fail(line, "只有切片或字符串支持 [a:b] 截取。")
			return NilVal()
		}
		n := len(coll.Slice)
		if coll.Kind == KindString {
			n = len(coll.Str)
		}
		lo, hi := 0, n
		if x.Low != nil {
			lv := v.evalExpr(x.Low, e, lineMap)
			if lv.Kind != KindInt {
				v.fail(line, "切片下标必须是整数。")
				return NilVal()
			}
			lo = lv.Int
		}
		if x.High != nil {
			hv := v.evalExpr(x.High, e, lineMap)
			if hv.Kind != KindInt {
				v.fail(line, "切片下标必须是整数。")
				return NilVal()
			}
			hi = hv.Int
		}
		if lo < 0 || hi > n || lo > hi {
			v.fail(line, fmt.Sprintf("切片范围 [%d:%d] 越界（长度 %d）。", lo, hi, n))
			return NilVal()
		}
		if coll.Kind == KindString {
			return StringVal(coll.Str[lo:hi])
		}
		cp := make([]Value, hi-lo)
		for i := lo; i < hi; i++ {
			cp[i-lo] = coll.Slice[i].Clone()
		}
		return Value{Kind: KindSlice, ElemType: coll.ElemType, Slice: cp}

	case *ast.SelectorExpr:
		obj := v.evalExpr(x.X, e, lineMap)
		if v.errMsg != "" {
			return NilVal()
		}
		if obj.Kind != KindStruct {
			v.fail(line, fmt.Sprintf("无法从 %s 读取字段 .%s。", obj.TypeName(), x.Sel.Name))
			return NilVal()
		}
		val, ok := obj.FieldVals[x.Sel.Name]
		if !ok {
			v.fail(line, fmt.Sprintf("结构体 %s 没有字段 %s。", obj.StructName, x.Sel.Name))
			return NilVal()
		}
		return val

	case *ast.FuncLit:
		return Value{
			Kind: KindFunc,
			Fn:   &FuncVal{Params: extractParams(x.Type), Body: x.Body, Closure: e},
		}

	case *ast.CallExpr:
		val, _, _ := v.evalCallOrExpr(x, e, line, lineMap)
		return val

	default:
		v.fail(line, "暂不支持这个表达式写法。")
		return NilVal()
	}
}

func (v *vm) evalMapLookup(idx *ast.IndexExpr, e *env, line int, lineMap map[int]int) (Value, bool) {
	coll := v.evalExpr(idx.X, e, lineMap)
	key := v.evalExpr(idx.Index, e, lineMap)
	if v.errMsg != "" {
		return NilVal(), false
	}
	if coll.Kind != KindMap {
		v.fail(line, "v, ok := 写法只能用来查询 map。")
		return NilVal(), false
	}
	if key.Kind != KindString {
		v.fail(line, "map 的键必须是字符串。")
		return NilVal(), false
	}
	if val, ok := coll.Map[key.Str]; ok {
		return val, true
	}
	return zeroForType(coll.ElemType, v.structs), false
}

func (v *vm) evalComposite(x *ast.CompositeLit, e *env, line int, lineMap map[int]int) Value {
	tn := typeExprName(x.Type)
	if strings.HasPrefix(tn, "[]") {
		elem := tn[2:]
		items := make([]Value, 0, len(x.Elts))
		for _, elt := range x.Elts {
			items = append(items, v.evalExpr(elt, e, lineMap))
			if v.errMsg != "" {
				return NilVal()
			}
		}
		return Value{Kind: KindSlice, ElemType: elem, Slice: items}
	}
	if strings.HasPrefix(tn, "map[string]") {
		elem := strings.TrimPrefix(tn, "map[string]")
		m := map[string]Value{}
		for _, elt := range x.Elts {
			kv, ok := elt.(*ast.KeyValueExpr)
			if !ok {
				v.fail(line, "map 字面量需要写成 键: 值 的形式。")
				return NilVal()
			}
			k := v.evalExpr(kv.Key, e, lineMap)
			val := v.evalExpr(kv.Value, e, lineMap)
			if v.errMsg != "" {
				return NilVal()
			}
			if k.Kind != KindString {
				v.fail(line, "map 的键必须是字符串。")
				return NilVal()
			}
			m[k.Str] = val
		}
		return Value{Kind: KindMap, ElemType: elem, Map: m}
	}
	if def, ok := v.structs[tn]; ok {
		out := zeroForType(tn, v.structs)
		for i, elt := range x.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				fn := exprLabel(kv.Key)
				if _, exists := out.FieldVals[fn]; !exists {
					v.fail(line, fmt.Sprintf("结构体 %s 没有字段 %s。", tn, fn))
					return NilVal()
				}
				out.FieldVals[fn] = v.evalExpr(kv.Value, e, lineMap)
			} else {
				if i >= len(def.Fields) {
					v.fail(line, fmt.Sprintf("结构体 %s 只有 %d 个字段。", tn, len(def.Fields)))
					return NilVal()
				}
				out.FieldVals[def.Fields[i].Name] = v.evalExpr(elt, e, lineMap)
			}
			if v.errMsg != "" {
				return NilVal()
			}
		}
		return out
	}
	v.fail(line, fmt.Sprintf("未定义的类型「%s」。", tn))
	return NilVal()
}

func (v *vm) evalBinary(op token.Token, l, r Value, line int) Value {
	switch op {
	case token.EQL:
		if l.Kind != r.Kind {
			v.fail(line, fmt.Sprintf("不能把 %s 和 %s 直接用 == 比较。", l.TypeName(), r.TypeName()))
			return NilVal()
		}
		return BoolVal(l.Equal(r))
	case token.NEQ:
		if l.Kind != r.Kind {
			v.fail(line, fmt.Sprintf("不能把 %s 和 %s 直接用 != 比较。", l.TypeName(), r.TypeName()))
			return NilVal()
		}
		return BoolVal(!l.Equal(r))
	case token.ADD:
		if l.Kind == KindInt && r.Kind == KindInt {
			return IntVal(l.Int + r.Int)
		}
		if l.Kind == KindString && r.Kind == KindString {
			return StringVal(l.Str + r.Str)
		}
		v.fail(line, fmt.Sprintf("不能用 + 把 %s 和 %s 拼在一起。数字加数字，文字拼文字。", l.TypeName(), r.TypeName()))
		return NilVal()
	case token.SUB, token.MUL, token.QUO, token.REM:
		if l.Kind != KindInt || r.Kind != KindInt {
			v.fail(line, "加减乘除和取余只能用在整数上。")
			return NilVal()
		}
		switch op {
		case token.SUB:
			return IntVal(l.Int - r.Int)
		case token.MUL:
			return IntVal(l.Int * r.Int)
		case token.QUO:
			if r.Int == 0 {
				v.fail(line, "除数不能是 0。")
				return NilVal()
			}
			return IntVal(l.Int / r.Int)
		case token.REM:
			if r.Int == 0 {
				v.fail(line, "取余时右边不能是 0。")
				return NilVal()
			}
			return IntVal(l.Int % r.Int)
		}
	case token.LSS, token.LEQ, token.GTR, token.GEQ:
		if l.Kind != KindInt || r.Kind != KindInt {
			v.fail(line, "大小比较（< <= > >=）只能用在数字上。")
			return NilVal()
		}
		switch op {
		case token.LSS:
			return BoolVal(l.Int < r.Int)
		case token.LEQ:
			return BoolVal(l.Int <= r.Int)
		case token.GTR:
			return BoolVal(l.Int > r.Int)
		case token.GEQ:
			return BoolVal(l.Int >= r.Int)
		}
	}
	v.fail(line, "暂不支持这个运算符。")
	return NilVal()
}

func (v *vm) evalMultiCall(call *ast.CallExpr, e *env, line int, lineMap map[int]int) []Value {
	fnVal := v.evalExpr(call.Fun, e, lineMap)
	if v.errMsg != "" {
		return nil
	}
	if fnVal.Kind != KindFunc || fnVal.Fn == nil {
		v.fail(line, "这里调用的不是函数。")
		return nil
	}
	args := make([]Value, len(call.Args))
	for i, a := range call.Args {
		args[i] = v.evalExpr(a, e, lineMap)
		if v.errMsg != "" {
			return nil
		}
	}
	return v.invokeUserFunc(fnVal.Fn, args, line, lineMap)
}

func (v *vm) invokeUserFunc(fn *FuncVal, args []Value, line int, lineMap map[int]int) []Value {
	if len(args) != len(fn.Params) {
		v.fail(line, fmt.Sprintf("函数需要 %d 个参数，但传入了 %d 个。", len(fn.Params), len(args)))
		return nil
	}
	callEnv := newEnv(fn.Closure)
	for i, p := range fn.Params {
		callEnv.define(p, args[i].Clone(), false)
	}
	sig := v.execBlock(fn.Body.List, callEnv, lineMap)
	if sig.kind == flowReturn {
		return sig.vals
	}
	return nil
}

func (v *vm) evalCallOrExpr(expr ast.Expr, e *env, line int, lineMap map[int]int) (Value, *Action, string) {
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return v.evalExpr(expr, e, lineMap), nil, ""
	}
	name := callName(call.Fun)
	args := make([]Value, len(call.Args))
	for i, a := range call.Args {
		args[i] = v.evalExpr(a, e, lineMap)
		if v.errMsg != "" {
			return NilVal(), nil, ""
		}
	}

	// Standard & pedagogical builtins
	switch name {
	case "fmt.Println":
		parts := make([]string, len(args))
		for i, a := range args {
			parts[i] = a.Display()
		}
		text := strings.Join(parts, " ")
		v.outputs = append(v.outputs, text)
		act := &Action{Line: line, Name: "fmt.Println", Args: []Value{StringVal(text)}}
		return IntVal(len(text)), act, fmt.Sprintf("输出「%s」", text)

	case "fmt.Sprint":
		parts := make([]string, len(args))
		for i, a := range args {
			parts[i] = a.Display()
		}
		return StringVal(strings.Join(parts, "")), nil, ""

	case "fmt.Sprintf":
		if len(args) == 0 || args[0].Kind != KindString {
			v.fail(line, "fmt.Sprintf 第一个参数必须是格式字符串。")
			return NilVal(), nil, ""
		}
		anyArgs := make([]any, len(args)-1)
		for i, a := range args[1:] {
			switch a.Kind {
			case KindInt:
				anyArgs[i] = a.Int
			case KindString:
				anyArgs[i] = a.Str
			case KindBool:
				anyArgs[i] = a.Bool
			default:
				anyArgs[i] = a.Display()
			}
		}
		return StringVal(fmt.Sprintf(args[0].Str, anyArgs...)), nil, ""

	case "len":
		if len(args) != 1 {
			v.fail(line, "len 需要传入 1 个切片、字符串或 map。")
			return NilVal(), nil, ""
		}
		switch args[0].Kind {
		case KindSlice:
			return IntVal(len(args[0].Slice)), nil, ""
		case KindString:
			return IntVal(len(args[0].Str)), nil, ""
		case KindMap:
			return IntVal(len(args[0].Map)), nil, ""
		default:
			v.fail(line, "len 只能计算切片、字符串或 map 的长度。")
			return NilVal(), nil, ""
		}

	case "append":
		if len(args) < 1 || args[0].Kind != KindSlice {
			v.fail(line, "append 的第一个参数必须是切片。")
			return NilVal(), nil, ""
		}
		cp := args[0].Clone()
		for _, item := range args[1:] {
			cp.Slice = append(cp.Slice, item.Clone())
		}
		return cp, nil, ""

	case "delete":
		if len(args) != 2 || args[0].Kind != KindMap || args[1].Kind != KindString {
			v.fail(line, "delete 需要传入一个 map 和字符串键，例如 delete(utxo, \"a\")。")
			return NilVal(), nil, ""
		}
		delete(args[0].Map, args[1].Str)
		act := &Action{Line: line, Name: "delete", Args: []Value{args[1]}}
		return NilVal(), act, fmt.Sprintf("从账本移除了「%s」", args[1].Str)

	case "strings.HasPrefix", "hasPrefix":
		if len(args) != 2 || args[0].Kind != KindString || args[1].Kind != KindString {
			v.fail(line, "hasPrefix 需要两个字符串参数。")
			return NilVal(), nil, ""
		}
		return BoolVal(strings.HasPrefix(args[0].Str, args[1].Str)), nil, ""

	case "sha256Hex", "hash":
		if len(args) != 1 {
			v.fail(line, name+" 需要传入 1 个参数（字符串或数字）。")
			return NilVal(), nil, ""
		}
		return StringVal(ShortSHA256(args[0].Display())), nil, ""

	case "merkleHash":
		if len(args) != 2 {
			v.fail(line, "merkleHash 需要左右两个指纹字符串。")
			return NilVal(), nil, ""
		}
		return StringVal(MerkleHash(args[0].Display(), args[1].Display())), nil, ""

	case "pubKey":
		if len(args) != 1 || args[0].Kind != KindString {
			v.fail(line, "pubKey 需要传入私钥字符串。")
			return NilVal(), nil, ""
		}
		return StringVal(DerivePubKey(args[0].Str)), nil, ""

	case "sign":
		if len(args) != 2 || args[0].Kind != KindString || args[1].Kind != KindString {
			v.fail(line, "sign 需要传入 (私钥, 原文) 两个字符串。")
			return NilVal(), nil, ""
		}
		return StringVal(SignMessage(args[0].Str, args[1].Str)), nil, ""

	case "verify":
		if len(args) != 3 || args[0].Kind != KindString || args[1].Kind != KindString || args[2].Kind != KindString {
			v.fail(line, "verify 需要依次传入 (公钥, 原文, 签名) 三个字符串。")
			return NilVal(), nil, ""
		}
		return BoolVal(VerifyMessage(args[0].Str, args[1].Str, args[2].Str)), nil, ""
	}

	// Level-injected world functions
	if fn, ok := v.builtins[name]; ok {
		res, narr, err := fn(line, args)
		if err != nil {
			v.fail(line, err.Error())
			return NilVal(), nil, ""
		}
		act := &Action{Line: line, Name: name, Args: args}
		return res, act, narr
	}

	// User-defined Go function
	fnVal := v.evalExpr(call.Fun, e, lineMap)
	if v.errMsg != "" {
		return NilVal(), nil, ""
	}
	if fnVal.Kind != KindFunc || fnVal.Fn == nil {
		v.fail(line, fmt.Sprintf("未定义的函数「%s」。检查拼写或大小写。", name))
		return NilVal(), nil, ""
	}
	rets := v.invokeUserFunc(fnVal.Fn, args, line, lineMap)
	if len(rets) > 0 {
		return rets[0], nil, fmt.Sprintf("调用 %s 得到 %s", name, rets[0].Inspect())
	}
	return NilVal(), nil, fmt.Sprintf("调用 %s", name)
}

// Cryptographic teaching primitives — deterministic, real SHA-256 based.

func ShortSHA256(data string) string {
	sum := sha256.Sum256([]byte(data))
	return hex.EncodeToString(sum[:])[:12]
}

func MerkleHash(left, right string) string {
	return ShortSHA256(left + "|" + right)
}

func DerivePubKey(priv string) string {
	return "pub_" + ShortSHA256("arc-pub:" + priv)[:8]
}

func SignMessage(priv, msg string) string {
	pub := DerivePubKey(priv)
	return "sig_" + ShortSHA256("arc-sig:" + pub + ":" + msg)[:10]
}

func VerifyMessage(pub, msg, sig string) bool {
	if !strings.HasPrefix(pub, "pub_") || !strings.HasPrefix(sig, "sig_") {
		return false
	}
	expected := "sig_" + ShortSHA256("arc-sig:" + pub + ":" + msg)[:10]
	return sig == expected
}

func callName(x ast.Expr) string {
	switch e := x.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return callName(e.X) + "." + e.Sel.Name
	default:
		return ""
	}
}

func exprLabel(x ast.Expr) string {
	switch e := x.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return exprLabel(e.X) + "." + e.Sel.Name
	case *ast.IndexExpr:
		return exprLabel(e.X) + "[" + exprLabel(e.Index) + "]"
	case *ast.BasicLit:
		return e.Value
	default:
		return "值"
	}
}

func typeExprName(x ast.Expr) string {
	if x == nil {
		return ""
	}
	switch t := x.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.ArrayType:
		return "[]" + typeExprName(t.Elt)
	case *ast.MapType:
		return "map[" + typeExprName(t.Key) + "]" + typeExprName(t.Value)
	default:
		return ""
	}
}

func splitTopLevel(src string) (topDecls, mainBody string, lineMap map[int]int) {
	lines := strings.Split(strings.ReplaceAll(src, "\r", ""), "\n")
	var declBuf, bodyBuf []string
	var declOrig, bodyOrig []int

	inDecl := false
	depth := 0
	for i, raw := range lines {
		trim := strings.TrimSpace(raw)
		if !inDecl && (strings.HasPrefix(trim, "func ") || strings.HasPrefix(trim, "type ")) {
			inDecl = true
			depth = 0
		}
		if inDecl {
			declBuf = append(declBuf, raw)
			declOrig = append(declOrig, i+1)
			depth += strings.Count(raw, "{") - strings.Count(raw, "}")
			if depth <= 0 && strings.Contains(raw, "}") {
				inDecl = false
			}
		} else {
			bodyBuf = append(bodyBuf, raw)
			bodyOrig = append(bodyOrig, i+1)
		}
	}

	lineMap = map[int]int{}
	// Line 1 is "package main"
	cur := 2
	for _, orig := range declOrig {
		lineMap[cur] = orig
		cur++
	}
	// Next line is "func main() {"
	cur++
	for _, orig := range bodyOrig {
		lineMap[cur] = orig
		cur++
	}
	top := strings.Join(declBuf, "\n")
	if top != "" {
		top += "\n"
	}
	return top, strings.Join(bodyBuf, "\n"), lineMap
}

func findChinesePunct(src string) string {
	inStr := false
	for i := 0; i < len(src); i++ {
		if src[i] == '"' && (i == 0 || src[i-1] != '\\') {
			inStr = !inStr
		}
		if inStr {
			continue
		}
		rest := src[i:]
		for _, p := range []string{"（", "）", "“", "”", "；", "：", "，", "【", "】", "｛", "｝"} {
			if strings.HasPrefix(rest, p) {
				return p
			}
		}
	}
	return ""
}

func findLineOf(src, sub string) int {
	for i, line := range strings.Split(src, "\n") {
		if strings.Contains(line, sub) {
			return i + 1
		}
	}
	return 1
}

func friendlySyntaxError(raw string) string {
	switch {
	case strings.Contains(raw, "expected ')'"):
		return "少了一个右括号 )，检查括号是否成对。"
	case strings.Contains(raw, "expected '}'"):
		return "少了一个右大括号 }，检查 if 或 for 代码块有没有闭合。"
	case strings.Contains(raw, "string literal not terminated"):
		return "双引号没有配对闭合，检查字符串末尾是不是少了 \"。"
	case strings.Contains(raw, "expected operand"):
		return "运算符旁边缺少数值或变量，检查是不是留空了。"
	default:
		return "语法还没写完整，检查括号、引号和每行语句格式。"
	}
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}
