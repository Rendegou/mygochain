package invasion

import (
	"arcchain/internal/bench"
	"testing"
)

func TestAll8WavesRealBenchmarks(t *testing.T) {
	eng := bench.NewEngine()
	if !eng.Available() {
		t.Skip("go compiler not in PATH")
	}
	waves := AllWaves()
	if len(waves) != 8 {
		t.Fatalf("expected 8 waves, got %d", len(waves))
	}
	for _, w := range waves {
		t.Run(w.ID, func(t *testing.T) {
			// 1. Starter should NOT get GOLD (it's the slow/naive code!)
			sRep := eng.Evaluate(w.Starter, w.Harness, w.SLA)
			t.Logf("[STARTER]   tier=%-14s ns/op=%8.1f  B/op=%5d  allocs=%2d  escapes=%d  err=%q",
				sRep.Tier.Label(), sRep.NsPerOp, sRep.BytesPerOp, sRep.AllocsPerOp, len(sRep.Escapes), sRep.FailReason)
			if sRep.Tier == bench.TierGold {
				t.Errorf("wave %s starter unexpectedly reached GOLD!", w.ID)
			}

			// 2. Reference MUST compile, pass, and achieve GOLD OVERDRIVE!
			rRep := eng.Evaluate(w.Reference, w.Harness, w.SLA)
			t.Logf("[REFERENCE] tier=%-14s ns/op=%8.1f  B/op=%5d  allocs=%2d  escapes=%d  err=%q",
				rRep.Tier.Label(), rRep.NsPerOp, rRep.BytesPerOp, rRep.AllocsPerOp, len(rRep.Escapes), rRep.FailReason)
			if !rRep.Compiled || !rRep.Passed {
				t.Fatalf("wave %s reference failed: compileErr=%q fail=%q\nraw:\n%s",
					w.ID, rRep.CompileErr, rRep.FailReason, rRep.RawBench)
			}
			if rRep.Tier != bench.TierGold {
				t.Errorf("wave %s reference got %s (ns/op=%.1f, allocs=%d, structSz=%d, metrics=%v), expected GOLD (SLA=%+v)",
					w.ID, rRep.Tier.Label(), rRep.NsPerOp, rRep.AllocsPerOp, rRep.StructSize, rRep.Metrics, w.SLA)
			}
		})
	}
}
