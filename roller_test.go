package diceroll

import (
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
