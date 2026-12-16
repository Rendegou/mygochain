package govm

import (
	"strings"
	"testing"
)

func TestBasicGoAndTracing(t *testing.T) {
	src := `coins := 5
coins += 3
a, b := coins, 2
a, b = b, a
fmt.Println(a, b)`
	res := Run(src, Options{})
	if res.Error != "" {
		t.Fatalf("unexpected error at line %d: %s", res.ErrLine, res.Error)
	}
	if len(res.Outputs) != 1 || res.Outputs[0] != "2 8" {
		t.Fatalf("unexpected outputs: %v", res.Outputs)
	}
	if len(res.Frames) != 5 {
		t.Fatalf("expected 5 frames, got %d", len(res.Frames))
	}
	if res.Vars["coins"].Int != 8 || res.Vars["a"].Int != 2 || res.Vars["b"].Int != 8 {
		t.Fatalf("unexpected final vars: %#v", res.Vars)
	}
}

func TestLoopsSlicesMapsStructsFuncs(t *testing.T) {
	src := `type Block struct {
	Height int
	Data   string
}
func addFee(x int) int {
	return x - 1
}
items := []int{4, 7, 9}
items = append(items, 5)
sum := 0
for _, v := range items {
	if v >= 5 {
		sum += addFee(v)
	}
}
book := map[string]int{"Ada": 0, "Bob": 10}
n, ok := book["Ada"]
delete(book, "Bob")
b := Block{Height: 1, Data: "genesis"}
b.Height++
fmt.Println(sum, n, ok, len(book), b.Height)`
	res := Run(src, Options{})
	if res.Error != "" {
		t.Fatalf("unexpected error at line %d: %s", res.ErrLine, res.Error)
	}
	// items >= 5 are 7, 9, 5 -> addFee gives 6 + 8 + 4 = 18
	if len(res.Outputs) != 1 || res.Outputs[0] != "18 0 true 1 2" {
		t.Fatalf("unexpected outputs: %v", res.Outputs)
	}
}

func TestCryptoHelpersAndMining(t *testing.T) {
	src := `priv := "alice-secret"
pub := pubKey(priv)
msg := "A->B:7"
sig := sign(priv, msg)
ok1 := verify(pub, msg, sig)
ok2 := verify(pub, "A->B:99", sig)
win := -1
for nonce := 0; nonce < 200; nonce++ {
	h := sha256Hex(fmt.Sprintf("blk:%d", nonce))
	if hasPrefix(h, "0") {
		win = nonce
		break
	}
}
fmt.Println(ok1, ok2, win >= 0)`
	res := Run(src, Options{})
	if res.Error != "" {
		t.Fatalf("unexpected error at line %d: %s", res.ErrLine, res.Error)
	}
	if len(res.Outputs) != 1 || res.Outputs[0] != "true false true" {
		t.Fatalf("unexpected outputs: %v", res.Outputs)
	}
}

func TestFriendlyErrors(t *testing.T) {
	cases := []struct {
		src  string
		want string
	}{
		{"fmt.Println（1）", "中文标点"},
		{"x = 5", "还没创建"},
		{"x := 5 / 0", "不能是 0"},
		{"for { }", "步数太多"},
		{"x := \"a\" + 1", "拼在一起"},
	}
	for _, tc := range cases {
		res := Run(tc.src, Options{})
		if res.Error == "" || !strings.Contains(res.Error, tc.want) {
			t.Errorf("src=%q got err=%q want substring %q", tc.src, res.Error, tc.want)
		}
	}
}
