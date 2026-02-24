package diceroll

import (
	"math/rand"
	"reflect"
	"strings"
	"testing"
)

func TestRollExpressionBasicAndChecks(t *testing.T) {
	total, breakdown, err := RollExpression("2d1+d1+5")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 8 {
		t.Fatalf("expected total 8, got %d", total)
	}
	if !strings.Contains(breakdown, "2d1(") || !strings.Contains(breakdown, "1d1(") || !strings.Contains(breakdown, " = 8") {
		t.Fatalf("unexpected breakdown: %q", breakdown)
	}

	total, breakdown, err = RollExpression("d1c>0 d1+3")
	if err != nil {
		t.Fatalf("unexpected crit check error: %v", err)
	}
	if total != 1 || !strings.Contains(breakdown, "-> 2d1(") || !strings.Contains(breakdown, "= 5") {
		t.Fatalf("expected doubled dice on crit success, got total=%d breakdown=%q", total, breakdown)
	}

	total, breakdown, err = RollExpression("d1cd>0 1d1+2")
	if err != nil {
		t.Fatalf("unexpected daggerheart cd check error: %v", err)
	}
	if total != 1 || !strings.Contains(breakdown, "->") || !strings.Contains(breakdown, " + 1") || !strings.Contains(breakdown, "= 4") {
		t.Fatalf("expected daggerheart crit bonus on success expr, got total=%d breakdown=%q", total, breakdown)
	}

	total, breakdown, err = RollExpression("d1cp>0 1d1+2")
	if err != nil {
		t.Fatalf("unexpected daggerheart cp alias check error: %v", err)
	}
	if total != 1 || !strings.Contains(breakdown, "->") || !strings.Contains(breakdown, " + 1") || !strings.Contains(breakdown, "= 4") {
		t.Fatalf("expected daggerheart alias crit bonus on success expr, got total=%d breakdown=%q", total, breakdown)
	}
}

func TestParseRollBatchAndExpand(t *testing.T) {
	expr, times, err := ParseRollBatch("1d20+5>10x3")
	if err != nil || expr != "1d20+5>10" || times != 3 {
		t.Fatalf("unexpected parse: expr=%q times=%d err=%v", expr, times, err)
	}
	values, err := ExpandRollInput("d2,d3,d4")
	if err != nil {
		t.Fatalf("unexpected expand error: %v", err)
	}
	if !reflect.DeepEqual(values, []string{"d2", "d3", "d4"}) {
		t.Fatalf("unexpected expand: %#v", values)
	}
}

func TestChooseMode(t *testing.T) {
	if got := ChooseMode('v', 7, 13); got != 13 {
		t.Fatalf("v mode should choose max, got %d", got)
	}
	if got := ChooseMode('s', 7, 13); got != 7 {
		t.Fatalf("s mode should choose min, got %d", got)
	}
}

func TestSpecialDieD(t *testing.T) {
	total, breakdown, err := RollExpression("d")
	if err != nil {
		t.Fatalf("unexpected d error: %v", err)
	}
	if total < 2 || total > 24 {
		t.Fatalf("special d total out of range: %d", total)
	}
	if !strings.Contains(breakdown, "d(") {
		t.Fatalf("expected d breakdown, got %q", breakdown)
	}
	if !strings.Contains(breakdown, "speranza") &&
		!strings.Contains(breakdown, "paura") &&
		!strings.Contains(breakdown, "critico") {
		t.Fatalf("expected d trait in breakdown, got %q", breakdown)
	}
}

func TestSpecialDieDActsLikeCDInCheck(t *testing.T) {
	foundCritPath := false
	for i := 0; i < 1200; i++ {
		total, breakdown, err := RollExpression("d > -1 d1+2")
		if err != nil {
			t.Fatalf("unexpected d check error: %v", err)
		}
		if total < 2 || total > 24 {
			t.Fatalf("special d total out of range in check: %d", total)
		}
		if strings.Contains(breakdown, "->") {
			// When "d" is critico (same dice), success expression gets +1 (max of d1).
			if strings.Contains(breakdown, " + 1 = 4") || strings.Contains(breakdown, "+ 1 = 4") {
				if !strings.Contains(breakdown, "critico") {
					t.Fatalf("expected critico-triggered path, got %q", breakdown)
				}
				foundCritPath = true
				break
			}
		}
	}
	if !foundCritPath {
		t.Fatal("expected at least one crit-triggered d check path with +1 bonus")
	}
}

func TestSpecialDieDCriticoAutoSuccessRegardlessThreshold(t *testing.T) {
	// Threshold is impossible for "d" (max 24), so any success path must come from critico auto-success.
	for i := 0; i < 5000; i++ {
		total, breakdown, err := RollExpression("d > 100 d1+3")
		if err != nil {
			t.Fatalf("unexpected d auto-success error: %v", err)
		}
		if total < 2 || total > 24 {
			t.Fatalf("special d total out of range: %d", total)
		}
		if strings.Contains(breakdown, "critico") && strings.Contains(breakdown, "->") {
			if !strings.Contains(breakdown, "= 5") {
				t.Fatalf("expected critico success expr with dagger bonus, got %q", breakdown)
			}
			return
		}
	}
	t.Fatal("expected at least one critico auto-success path for special die d")
}

func TestClassicCriticoCAutoSuccessRegardlessThreshold(t *testing.T) {
	// d1c always crits (max is 1), threshold is impossible, should still be automatic success.
	total, breakdown, err := RollExpression("d1c > 2")
	if err != nil {
		t.Fatalf("unexpected classic c auto-success error: %v", err)
	}
	if total != 1 {
		t.Fatalf("unexpected total for d1c: %d", total)
	}
	if !strings.HasSuffix(breakdown, " ok") {
		t.Fatalf("expected automatic success on classic c critico, got %q", breakdown)
	}
}

func TestExplodingSuffixE(t *testing.T) {
	rand.Seed(1)
	foundExplosion := false
	for i := 0; i < 200; i++ {
		total, breakdown, err := RollExpression("d6e")
		if err != nil {
			t.Fatalf("unexpected exploding dice error: %v", err)
		}
		if !strings.Contains(breakdown, "1d6e(") {
			t.Fatalf("expected exploding suffix in breakdown, got %q", breakdown)
		}
		if strings.Contains(breakdown, "!") {
			foundExplosion = true
			if total <= 6 {
				t.Fatalf("expected exploded total > 6, got %d breakdown=%q", total, breakdown)
			}
			break
		}
	}
	if !foundExplosion {
		t.Fatal("expected at least one exploding roll marker '!'")
	}
}

func TestExplodingSuffixERejectsD1(t *testing.T) {
	if _, _, err := RollExpression("d1e"); err == nil {
		t.Fatal("expected error for d1e")
	}
}
