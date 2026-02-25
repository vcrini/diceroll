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
	if got := ChooseMode('a', 7, 13); got != 13 {
		t.Fatalf("a alias mode should choose max, got %d", got)
	}
	if got := ChooseMode('s', 7, 13); got != 7 {
		t.Fatalf("s mode should choose min, got %d", got)
	}
	if got := ChooseMode('d', 7, 13); got != 7 {
		t.Fatalf("d alias mode should choose min, got %d", got)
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

func TestUpperDTraitAndDestinyDie(t *testing.T) {
	rand.Seed(2)
	foundDestinyChoice := false
	for i := 0; i < 300; i++ {
		total, breakdown, err := RollExpression("D8+1")
		if err != nil {
			t.Fatalf("unexpected D roll error: %v", err)
		}
		if total <= 0 {
			t.Fatalf("unexpected non-positive D total: %d (%q)", total, breakdown)
		}
		if !strings.Contains(breakdown, "destino:") || !strings.Contains(breakdown, "max=") {
			t.Fatalf("expected destiny max breakdown, got %q", breakdown)
		}
		if strings.Contains(breakdown, "(destino)") {
			foundDestinyChoice = true
			break
		}
	}
	if !foundDestinyChoice {
		t.Fatal("expected at least one roll where destiny die is selected")
	}
}

func TestUpperDRejectsOneSidedTraitDie(t *testing.T) {
	if _, _, err := RollExpression("D1+1"); err == nil {
		t.Fatal("expected error for D1+1")
	}
}

func TestUpperD2IncludesDestinyAndExplodingNotation(t *testing.T) {
	rand.Seed(3)
	_, breakdown, err := RollExpression("D2+1")
	if err != nil {
		t.Fatalf("unexpected D2+1 error: %v", err)
	}
	if !strings.Contains(breakdown, "1d2e(") {
		t.Fatalf("expected exploding trait die notation, got %q", breakdown)
	}
	if !strings.Contains(breakdown, "destino: 1d6e(") {
		t.Fatalf("expected destiny die notation, got %q", breakdown)
	}
}

func TestExpandRollInputWithCheckAndBatch(t *testing.T) {
	values, err := ExpandRollInput("D8>3 2d8+1x4")
	if err != nil {
		t.Fatalf("unexpected expand error: %v", err)
	}
	if len(values) != 4 {
		t.Fatalf("expected 4 expanded expressions, got %d (%#v)", len(values), values)
	}
	for i := range values {
		if values[i] != "D8>3 2d8+1" {
			t.Fatalf("unexpected expanded[%d]=%q", i, values[i])
		}
	}
}

func TestRollExpressionLabeledGroups(t *testing.T) {
	total, breakdown, err := RollExpression("(4d1+1:slash)+(3d1:acid)")
	if err != nil {
		t.Fatalf("unexpected labeled groups error: %v", err)
	}
	if total != 8 {
		t.Fatalf("expected total 8, got %d", total)
	}
	if breakdown != "5 (slash) + 3 (acid) = 8" {
		t.Fatalf("unexpected labeled breakdown: %q", breakdown)
	}
}

func TestRollExpressionLabeledGroupsWithNestedParens(t *testing.T) {
	total, breakdown, err := RollExpression("((2d1+1):piercing)+(1d1:fire)")
	if err != nil {
		t.Fatalf("unexpected nested labeled groups error: %v", err)
	}
	if total != 4 {
		t.Fatalf("expected total 4, got %d", total)
	}
	if breakdown != "3 (piercing) + 1 (fire) = 4" {
		t.Fatalf("unexpected nested labeled breakdown: %q", breakdown)
	}
}

func TestModeAliasesAAndD(t *testing.T) {
	total, breakdown, err := RollExpression("d1a+1")
	if err != nil {
		t.Fatalf("unexpected d1a error: %v", err)
	}
	if total != 2 || !strings.Contains(breakdown, "1d1a(") {
		t.Fatalf("expected alias a to be preserved in breakdown, got total=%d breakdown=%q", total, breakdown)
	}

	total, breakdown, err = RollExpression("d1d+1")
	if err != nil {
		t.Fatalf("unexpected d1d error: %v", err)
	}
	if total != 2 || !strings.Contains(breakdown, "1d1d(") {
		t.Fatalf("expected alias d to be preserved in breakdown, got total=%d breakdown=%q", total, breakdown)
	}
}
