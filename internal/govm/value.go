// Package govm provides a sandboxed, step-tracing Go AST interpreter designed for teaching.
package govm

import (
	"fmt"
	"go/ast"
	"sort"
	"strings"
)

type Kind int

const (
	KindNil Kind = iota
	KindInt
	KindString
	KindBool
	KindSlice
	KindMap
	KindStruct
	KindFunc
)

type StructDef struct {
	Name   string
	Fields []FieldDef
}

type FieldDef struct {
	Name string
	Type string
}

type FuncVal struct {
	Name    string
	Params  []string
	Body    *ast.BlockStmt
	Closure *env
}

type Value struct {
	Kind       Kind
	Int        int
	Str        string
	Bool       bool
	ElemType   string
	Slice      []Value
	Map        map[string]Value
	StructName string
	Fields     []string
	FieldVals  map[string]Value
	Fn         *FuncVal
}

func IntVal(n int) Value       { return Value{Kind: KindInt, Int: n} }
func StringVal(s string) Value { return Value{Kind: KindString, Str: s} }
func BoolVal(b bool) Value     { return Value{Kind: KindBool, Bool: b} }
func NilVal() Value            { return Value{Kind: KindNil} }

func IntSliceVal(nums ...int) Value {
	s := make([]Value, len(nums))
	for i, n := range nums {
		s[i] = IntVal(n)
	}
	return Value{Kind: KindSlice, ElemType: "int", Slice: s}
}

func StringSliceVal(items ...string) Value {
	s := make([]Value, len(items))
	for i, x := range items {
		s[i] = StringVal(x)
	}
	return Value{Kind: KindSlice, ElemType: "string", Slice: s}
}

func StringIntMapVal(m map[string]int) Value {
	out := make(map[string]Value, len(m))
	for k, v := range m {
		out[k] = IntVal(v)
	}
	return Value{Kind: KindMap, ElemType: "int", Map: out}
}

func StringBoolMapVal(m map[string]bool) Value {
	out := make(map[string]Value, len(m))
	for k, v := range m {
		out[k] = BoolVal(v)
	}
	return Value{Kind: KindMap, ElemType: "bool", Map: out}
}

func (v Value) Clone() Value {
	switch v.Kind {
	case KindSlice:
		cp := make([]Value, len(v.Slice))
		for i, x := range v.Slice {
			cp[i] = x.Clone()
		}
		v.Slice = cp
	case KindMap:
		cp := make(map[string]Value, len(v.Map))
		for k, x := range v.Map {
			cp[k] = x.Clone()
		}
		v.Map = cp
	case KindStruct:
		cpF := append([]string(nil), v.Fields...)
		cpV := make(map[string]Value, len(v.FieldVals))
		for k, x := range v.FieldVals {
			cpV[k] = x.Clone()
		}
		v.Fields = cpF
		v.FieldVals = cpV
	}
	return v
}

func (v Value) TypeName() string {
	switch v.Kind {
	case KindInt:
		return "int"
	case KindString:
		return "string"
	case KindBool:
		return "bool"
	case KindSlice:
		if v.ElemType != "" {
			return "[]" + v.ElemType
		}
		return "slice"
	case KindMap:
		if v.ElemType != "" {
			return "map[string]" + v.ElemType
		}
		return "map"
	case KindStruct:
		if v.StructName != "" {
			return v.StructName
		}
		return "struct"
	case KindFunc:
		return "func"
	default:
		return "nil"
	}
}

// Display formats a value for learner-friendly output and console printing.
func (v Value) Display() string {
	switch v.Kind {
	case KindInt:
		return fmt.Sprintf("%d", v.Int)
	case KindString:
		return v.Str
	case KindBool:
		if v.Bool {
			return "true"
		}
		return "false"
	case KindSlice:
		parts := make([]string, len(v.Slice))
		for i, x := range v.Slice {
			parts[i] = x.Display()
		}
		return "[" + strings.Join(parts, " ") + "]"
	case KindMap:
		keys := make([]string, 0, len(v.Map))
		for k := range v.Map {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			parts = append(parts, fmt.Sprintf("%s:%s", k, v.Map[k].Display()))
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case KindStruct:
		parts := make([]string, 0, len(v.Fields))
		for _, f := range v.Fields {
			parts = append(parts, fmt.Sprintf("%s:%s", f, v.FieldVals[f].Inspect()))
		}
		return v.StructName + "{" + strings.Join(parts, ", ") + "}"
	case KindFunc:
		return "func()"
	default:
		return "nil"
	}
}

// Inspect formats a value for the live variable watch panel (strings show quotes).
func (v Value) Inspect() string {
	if v.Kind == KindString {
		return fmt.Sprintf("%q", v.Str)
	}
	return v.Display()
}

func (v Value) Equal(o Value) bool {
	if v.Kind != o.Kind {
		return false
	}
	switch v.Kind {
	case KindNil:
		return true
	case KindInt:
		return v.Int == o.Int
	case KindString:
		return v.Str == o.Str
	case KindBool:
		return v.Bool == o.Bool
	case KindSlice:
		if len(v.Slice) != len(o.Slice) {
			return false
		}
		for i := range v.Slice {
			if !v.Slice[i].Equal(o.Slice[i]) {
				return false
			}
		}
		return true
	case KindStruct:
		if v.StructName != o.StructName || len(v.Fields) != len(o.Fields) {
			return false
		}
		for _, f := range v.Fields {
			if !v.FieldVals[f].Equal(o.FieldVals[f]) {
				return false
			}
		}
		return true
	default:
		return false
	}
}

func zeroForType(typeName string, structs map[string]StructDef) Value {
	switch typeName {
	case "int":
		return IntVal(0)
	case "string":
		return StringVal("")
	case "bool":
		return BoolVal(false)
	case "[]int":
		return Value{Kind: KindSlice, ElemType: "int"}
	case "[]string":
		return Value{Kind: KindSlice, ElemType: "string"}
	case "map[string]int":
		return Value{Kind: KindMap, ElemType: "int", Map: map[string]Value{}}
	case "map[string]bool":
		return Value{Kind: KindMap, ElemType: "bool", Map: map[string]Value{}}
	}
	if def, ok := structs[typeName]; ok {
		vals := make(map[string]Value, len(def.Fields))
		fields := make([]string, 0, len(def.Fields))
		for _, f := range def.Fields {
			fields = append(fields, f.Name)
			vals[f.Name] = zeroForType(f.Type, structs)
		}
		return Value{Kind: KindStruct, StructName: def.Name, Fields: fields, FieldVals: vals}
	}
	return NilVal()
}

// VarSnapshot captures a single visible variable at a specific execution step.
type VarSnapshot struct {
	Name    string
	Type    string
	Value   string
	Raw     Value
	Changed bool
}

// Action records a domain-specific call made by learner code (e.g. deliver, approve, addBlock).
type Action struct {
	Line int
	Name string
	Args []Value
}

// Frame captures one step of program execution for live animation and variable inspection.
type Frame struct {
	Line      int
	Narration string
	Action    *Action
	Vars      []VarSnapshot
	Outputs   []string
}

// BuiltinFunc handles an injected level-specific function call.
type BuiltinFunc func(line int, args []Value) (Value, string, error)

// Options configures a single VM execution.
type Options struct {
	MaxSteps int
	Globals  map[string]Value
	Structs  map[string]StructDef
	Builtins map[string]BuiltinFunc
	Hidden   map[string]bool // globals hidden from the learner's watch panel if desired
}

// Result holds the complete execution trace, final variable state, outputs, actions, and any error.
type Result struct {
	Frames  []Frame
	Outputs []string
	Actions []Action
	Vars    map[string]Value
	Error   string
	ErrLine int
}
