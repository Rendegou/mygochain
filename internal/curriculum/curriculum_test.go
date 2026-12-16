package curriculum

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAll28Levels(t *testing.T) {
	levels := AllLevels()
	if len(levels) != 28 {
		t.Fatalf("expected 28 levels, got %d", len(levels))
	}
	for _, lvl := range levels {
		t.Run(lvl.Title, func(t *testing.T) {
			if _, ok, _ := lvl.Eval(lvl.Starter); ok {
				t.Errorf("level %02d (%s) starter solves itself", lvl.Number, lvl.Title)
			}
			res, ok, msg := lvl.Eval(lvl.Solution)
			if !ok {
				t.Errorf("level %02d (%s) solution failed: %s (err=%s)", lvl.Number, lvl.Title, msg, res.Error)
			}
			if len(res.Frames) == 0 {
				t.Errorf("level %02d (%s) produced 0 trace frames", lvl.Number, lvl.Title)
			}
		})
	}
}

func TestCustomJSONPackLoading(t *testing.T) {
	dir := t.TempDir()
	raw := `[{"chapter":"自定义","title":"乘法练习","goal":"算出 6*7","scene":"crates","starter":"x := 0","solution":"x := 6 * 7","expect_vars":{"x":"42"},"takeaway":"乘法完成"}]`
	if err := os.WriteFile(filepath.Join(dir, "demo.json"), []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	packs := LoadCustomPacks(dir, 29)
	if len(packs) != 1 {
		t.Fatalf("expected 1 pack level, got %d", len(packs))
	}
	if _, ok, msg := packs[0].Eval(packs[0].Solution); !ok {
		t.Fatalf("pack solution failed: %s", msg)
	}
}
