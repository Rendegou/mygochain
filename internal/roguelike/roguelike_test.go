package roguelike

import "testing"

func TestFullRoguelikeRun(t *testing.T) {
	run := NewRun()
	if len(run.Waves) != 6 {
		t.Fatalf("expected 6 waves, got %d", len(run.Waves))
	}
	for i := 0; i < len(run.Waves); i++ {
		w := run.CurrentWave()
		// Starter should fail and deduct 1 life or shield.
		if ok, _ := run.Submit(w.Starter); ok {
			t.Fatalf("wave %d starter unexpectedly passed", w.Number)
		}
		// Reset life to keep testing all 6 waves cleanly.
		run.Lives = 3
		ok, msg := run.Submit(w.Solution)
		if !ok {
			t.Fatalf("wave %d solution failed: %s", w.Number, msg)
		}
		if i < len(run.Waves)-1 {
			if !run.Choosing || len(run.Offer) != 3 {
				t.Fatalf("expected 3 relic offers after wave %d", w.Number)
			}
			run.PickRelic(0)
		}
	}
	if !run.Won {
		t.Fatalf("expected run to be won after clearing all 6 waves")
	}
	if run.Crystals <= 0 {
		t.Fatalf("expected positive crystals, got %d", run.Crystals)
	}
}
