// Package diceroll è un'utility per il lancio dei dadi
package diceroll

import (
	"errors"
	"fmt"
	"math/rand"
	"regexp"
	"strconv"
	"strings"
)

var (
	diceBatchRe         = regexp.MustCompile(`(?i)^(.*?)(?:\s*x\s*(\d+))$`)
	diceTermForDoubleRe = regexp.MustCompile(`(?i)(\d*)d(\d+[a-zA-Z]*)`)
	diceTermRe          = regexp.MustCompile(`(?i)(\d*)d(\d+[a-zA-Z]*)`)
)

func ExpandRollInput(input string) ([]string, error) {
	parts := strings.Split(input, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		expr, times, err := ParseRollBatch(p)
		if err != nil {
			return nil, err
		}
		for range times {
			out = append(out, expr)
		}
	}
	if len(out) == 0 {
		return nil, errors.New("vuota")
	}
	return out, nil
}

func ParseRollBatch(input string) (expr string, times int, err error) {
	s := strings.TrimSpace(input)
	if s == "" {
		return "", 0, errors.New("vuota")
	}
	if m := diceBatchRe.FindStringSubmatch(s); len(m) == 3 {
		expr = strings.TrimSpace(m[1])
		if expr == "" {
			return "", 0, errors.New("espressione vuota")
		}
		n, convErr := strconv.Atoi(strings.TrimSpace(m[2]))
		if convErr != nil || n <= 0 {
			return "", 0, errors.New("moltiplicatore non valido")
		}
		if n > 200 {
			return "", 0, errors.New("moltiplicatore troppo alto")
		}
		return expr, n, nil
	}
	return s, 1, nil
}

func RollExpression(expr string) (total int, breakdown string, err error) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return 0, "", errors.New("vuota")
	}
	if groups, ok := parseLabeledRollGroups(expr); ok {
		parts := make([]string, 0, len(groups))
		sum := 0
		for _, g := range groups {
			t, _, rollErr := RollExpression(g.Expr)
			if rollErr != nil {
				return 0, "", rollErr
			}
			sum += t
			parts = append(parts, fmt.Sprintf("%d (%s)", t, g.Label))
		}
		return sum, fmt.Sprintf("%s = %d", strings.Join(parts, " + "), sum), nil
	}
	fullExpr := expr
	checkTarget := 0
	hasCheck := false
	checkInclusive := false
	checkOnSuccessExpr := ""
	if opPos := strings.Index(expr, ">="); opPos >= 0 || strings.Contains(expr, ">") {
		op := ">"
		pos := strings.Index(expr, ">")
		if gePos := strings.Index(expr, ">="); gePos >= 0 && (pos < 0 || gePos <= pos) {
			op = ">="
			pos = gePos
			checkInclusive = true
		}
		if pos < 0 {
			return 0, "", errors.New("condizione > non valida")
		}
		expr = strings.TrimSpace(expr[:pos])
		condRaw := strings.TrimSpace(fullExpr[pos+len(op):])
		if expr == "" || condRaw == "" {
			return 0, "", errors.New("condizione > non valida")
		}
		m := regexp.MustCompile(`^([+-]?\d+)(?:\s+(.+))?$`).FindStringSubmatch(condRaw)
		if len(m) != 3 {
			return 0, "", fmt.Errorf("soglia non valida: %q", condRaw)
		}
		v, convErr := strconv.Atoi(strings.TrimSpace(m[1]))
		if convErr != nil {
			return 0, "", fmt.Errorf("soglia non valida: %q", condRaw)
		}
		checkTarget = v
		hasCheck = true
		checkOnSuccessExpr = strings.TrimSpace(m[2])
	}

	terms := make([]string, 0, 8)
	start := 0
	for i := 1; i < len(expr); i++ {
		if expr[i] == '+' || expr[i] == '-' {
			terms = append(terms, expr[start:i])
			start = i
		}
	}
	terms = append(terms, expr[start:])

	pieces := make([]string, 0, len(terms))
	destinyPieces := make([]string, 0, len(terms))
	sum := 0
	destinySum := 0
	hasDestinyDie := false
	critEnabledOnFirstDice := false
	critDoubleOnSuccess := false
	critDaggerOnSuccess := false
	critTriggered := false
	critAutoSuccess := false

	for termIndex, raw := range terms {
		token := strings.TrimSpace(raw)
		if token == "" {
			return 0, "", errors.New("token vuoto")
		}
		sign := 1
		switch token[0] {
		case '+':
			token = strings.TrimSpace(token[1:])
		case '-':
			sign = -1
			token = strings.TrimSpace(token[1:])
		}
		if token == "" {
			return 0, "", errors.New("token vuoto")
		}
		if token == "d" {
			r1 := rand.Intn(12) + 1
			r2 := rand.Intn(12) + 1
			termTotal := r1 + r2
			sum += sign * termTotal
			trait := "paura"
			switch {
			case r1 > r2:
				trait = "speranza"
			case r1 == r2:
				trait = "critico"
			}
			if termIndex == 0 {
				if hasCheck {
					// Special die "d" behaves like daggerheart critical in check expressions.
					critEnabledOnFirstDice = true
					critDaggerOnSuccess = true
				}
				if r1 == r2 {
					critTriggered = true
					if hasCheck {
						// Daggerheart special die: critical is always a success regardless of threshold.
						critAutoSuccess = true
					}
				}
			}
			termPiece := fmt.Sprintf("d(%d|%d %s)", r1, r2, trait)
			if sign < 0 {
				termPiece = "-" + termPiece
			}
			pieces = append(pieces, termPiece)
			continue
		}
		if i := strings.IndexAny(token, "dD"); i >= 0 {
			isDestinyDie := token[i] == 'D'
			countStr := strings.TrimSpace(token[:i])
			sidesStr := strings.TrimSpace(token[i+1:])
			count := 1
			if countStr != "" {
				v, convErr := strconv.Atoi(countStr)
				if convErr != nil || v <= 0 {
					return 0, "", fmt.Errorf("numero dadi non valido: %q", countStr)
				}
				count = v
			}
				sides, mode, modeDisplay, critSuffix, daggerCritSuffix, explodeSuffix, convErr := parseDiceSidesSpec(sidesStr)
			if convErr != nil {
				return 0, "", fmt.Errorf("facce non valide: %q", sidesStr)
			}
			if isDestinyDie {
				if sides <= 1 {
					return 0, "", fmt.Errorf("facce non valide: %q", sidesStr)
				}
				explodeSuffix = true
			}
			if termIndex == 0 {
				if critSuffix || daggerCritSuffix {
					critEnabledOnFirstDice = true
				}
				critDoubleOnSuccess = critSuffix
				critDaggerOnSuccess = daggerCritSuffix
			}
			if count > 1000 || sides > 100000 {
				return 0, "", errors.New("limite dadi superato")
			}
			rolls := make([]string, 0, count)
			destinyRolls := make([]string, 0, count)
			termTotal := 0
			destinyTermTotal := 0
			for i := 0; i < count; i++ {
				if mode == 0 {
					r, dieParts, hitMax := rollSingleDie(sides, 0, explodeSuffix)
					termTotal += r
					rolls = append(rolls, strings.Join(dieParts, "+"))
					if termIndex == 0 && critEnabledOnFirstDice && hitMax {
						critTriggered = true
					}
					if isDestinyDie {
						dr, dparts, _ := rollSingleDie(6, 0, true)
						destinyTermTotal += dr
						destinyRolls = append(destinyRolls, strings.Join(dparts, "+"))
					}
					continue
				}
				r, dieParts, hitMax := rollSingleDie(sides, mode, explodeSuffix)
				termTotal += r
				rolls = append(rolls, strings.Join(dieParts, "+"))
				if termIndex == 0 && critEnabledOnFirstDice && hitMax {
					critTriggered = true
				}
				if isDestinyDie {
					dr, dparts, _ := rollSingleDie(6, 0, true)
					destinyTermTotal += dr
					destinyRolls = append(destinyRolls, strings.Join(dparts, "+"))
				}
			}
			sum += sign * termTotal
			if isDestinyDie {
				hasDestinyDie = true
				destinySum += sign * destinyTermTotal
			}
				suffix := strings.Builder{}
				if modeDisplay != 0 {
					suffix.WriteByte(modeDisplay)
				}
			if critSuffix {
				suffix.WriteByte('c')
			}
			if daggerCritSuffix {
				suffix.WriteByte('d')
			}
			if explodeSuffix {
				suffix.WriteByte('e')
			}
			termPiece := fmt.Sprintf("%dd%d%s(%s)", count, sides, suffix.String(), strings.Join(rolls, "+"))
			if sign < 0 {
				termPiece = "-" + termPiece
			}
			pieces = append(pieces, termPiece)
			if isDestinyDie {
				destinyPiece := fmt.Sprintf("%dd6e(%s)", count, strings.Join(destinyRolls, "+"))
				if sign < 0 {
					destinyPiece = "-" + destinyPiece
				}
				destinyPieces = append(destinyPieces, destinyPiece)
			}
			continue
		}

		v, convErr := strconv.Atoi(token)
		if convErr != nil {
			return 0, "", fmt.Errorf("costante non valida: %q", token)
		}
		sum += sign * v
		if sign < 0 {
			pieces = append(pieces, "-"+strconv.Itoa(v))
		} else {
			pieces = append(pieces, strconv.Itoa(v))
		}
	}
	final := sum
	breakdown = fmt.Sprintf("%s = %d", strings.Join(pieces, " + "), sum)
	if sum < 0 {
		final = 0
		breakdown = fmt.Sprintf("%s -> 0", breakdown)
	}
	if hasDestinyDie {
		destinyFinal := destinySum
		destinyBreakdown := strings.Join(destinyPieces, " + ")
		if destinyFinal < 0 {
			destinyFinal = 0
			destinyBreakdown = destinyBreakdown + " -> 0"
		}
		chosen := final
		source := "tratto"
		if destinyFinal > chosen {
			chosen = destinyFinal
			source = "destino"
		}
		breakdown = fmt.Sprintf("%s | destino: %s = %d -> max=%d (%s)", breakdown, destinyBreakdown, destinyFinal, chosen, source)
		final = chosen
	}
	if hasCheck {
		success := final > checkTarget
		if checkInclusive {
			success = final >= checkTarget
		}
		if critDoubleOnSuccess && critTriggered {
			// Classic critical ("c") on first die: automatic success in checks.
			success = true
		}
		if critAutoSuccess {
			success = true
		}
		if checkOnSuccessExpr == "" {
			if success {
				breakdown += " ok"
			} else {
				breakdown += " ko"
			}
		} else {
			if success {
				successExpr := checkOnSuccessExpr
				if critEnabledOnFirstDice && critTriggered {
					if critDaggerOnSuccess {
						var ok bool
						successExpr, ok = daggerheartCriticalExpr(successExpr)
						if !ok {
							return 0, "", errors.New("espressione success non valida: nessun dado da massimizzare")
						}
					} else if critDoubleOnSuccess {
						successExpr = doubleDiceCounts(successExpr)
					}
				}
				_, successBreakdown, successErr := RollExpression(successExpr)
				if successErr != nil {
					return 0, "", fmt.Errorf("espressione success non valida: %w", successErr)
				}
				breakdown += " -> " + successBreakdown
			} else {
				breakdown += " ko"
			}
		}
	}
	return final, breakdown, nil
}

type labeledRollGroup struct {
	Expr  string
	Label string
}

func parseLabeledRollGroups(input string) ([]labeledRollGroup, bool) {
	s := strings.TrimSpace(input)
	if s == "" {
		return nil, false
	}
	groups := make([]labeledRollGroup, 0, 4)
	i := 0
	for i < len(s) {
		for i < len(s) && s[i] == ' ' {
			i++
		}
		if i >= len(s) || s[i] != '(' {
			return nil, false
		}
		i++
		start := i
		depth := 1
		for i < len(s) && depth > 0 {
			switch s[i] {
			case '(':
				depth++
			case ')':
				depth--
			}
			i++
		}
		if depth != 0 {
			return nil, false
		}
		inner := strings.TrimSpace(s[start : i-1])
		colon := strings.LastIndex(inner, ":")
		if colon <= 0 || colon >= len(inner)-1 {
			return nil, false
		}
		expr := strings.TrimSpace(inner[:colon])
		label := strings.TrimSpace(inner[colon+1:])
		if expr == "" || label == "" {
			return nil, false
		}
		expr = stripOuterParens(expr)
		groups = append(groups, labeledRollGroup{Expr: expr, Label: label})
		for i < len(s) && s[i] == ' ' {
			i++
		}
		if i >= len(s) {
			break
		}
		if s[i] != '+' {
			return nil, false
		}
		i++
	}
	if len(groups) == 0 {
		return nil, false
	}
	return groups, true
}

func stripOuterParens(s string) string {
	out := strings.TrimSpace(s)
	for len(out) >= 2 && out[0] == '(' && out[len(out)-1] == ')' {
		depth := 0
		ok := true
		for i := 0; i < len(out); i++ {
			switch out[i] {
			case '(':
				depth++
			case ')':
				depth--
				if depth < 0 {
					ok = false
					break
				}
				if depth == 0 && i != len(out)-1 {
					ok = false
					break
				}
			}
		}
		if !ok || depth != 0 {
			return out
		}
		out = strings.TrimSpace(out[1 : len(out)-1])
	}
	return out
}

func rollSingleDie(sides int, mode byte, explode bool) (total int, parts []string, hitMax bool) {
	if mode == 0 {
		for {
			r := rand.Intn(sides) + 1
			total += r
			part := strconv.Itoa(r)
			if explode && r == sides {
				part += "!"
			}
			parts = append(parts, part)
			if r == sides {
				hitMax = true
			}
			if !(explode && r == sides) {
				break
			}
		}
		return total, parts, hitMax
	}
	r1 := rand.Intn(sides) + 1
	r2 := rand.Intn(sides) + 1
	chosen := ChooseMode(mode, r1, r2)
	hitMax = chosen == sides
	parts = append(parts, fmt.Sprintf("%d|%d->%d", r1, r2, chosen))
	total += chosen
	if explode {
		for chosen == sides {
			extra := rand.Intn(sides) + 1
			total += extra
			part := strconv.Itoa(extra)
			if extra == sides {
				part += "!"
			}
			parts = append(parts, part)
			chosen = extra
		}
	}
	return total, parts, hitMax
}

func ChooseMode(mode byte, a int, b int) int {
	switch mode {
	case 'v', 'a':
		if a >= b {
			return a
		}
		return b
	case 's', 'd':
		if a <= b {
			return a
		}
		return b
	default:
		return a
	}
}

func parseDiceSidesSpec(spec string) (sides int, mode byte, modeDisplay byte, crit bool, daggerCrit bool, explode bool, err error) {
	m := regexp.MustCompile(`^(\d+)([a-zA-Z]*)$`).FindStringSubmatch(spec)
	if len(m) != 3 {
		return 0, 0, 0, false, false, false, errors.New("invalid sides spec")
	}
	sides, err = strconv.Atoi(m[1])
	if err != nil || sides <= 0 {
		return 0, 0, 0, false, false, false, errors.New("invalid sides")
	}
	suffix := strings.ToLower(strings.TrimSpace(m[2]))
	prev := rune(0)
	for _, ch := range suffix {
		switch ch {
		case 'v':
			if mode != 0 {
				return 0, 0, 0, false, false, false, errors.New("mode duplicate")
			}
			mode = 'v'
			modeDisplay = 'v'
		case 'a':
			if mode != 0 {
				return 0, 0, 0, false, false, false, errors.New("mode duplicate")
			}
			mode = 'v'
			modeDisplay = 'a'
		case 's':
			if mode != 0 {
				return 0, 0, 0, false, false, false, errors.New("mode duplicate")
			}
			mode = 's'
			modeDisplay = 's'
		case 'd':
			if prev == 'c' {
				daggerCrit = true
				break
			}
			if mode != 0 {
				return 0, 0, 0, false, false, false, errors.New("mode duplicate")
			}
			mode = 's'
			modeDisplay = 'd'
		case 'c':
			crit = true
		case 'p':
			daggerCrit = true
		case 'e':
			explode = true
		default:
			return 0, 0, 0, false, false, false, errors.New("unknown suffix")
		}
		prev = ch
	}
	if explode && sides == 1 {
		return 0, 0, 0, false, false, false, errors.New("explode requires sides > 1")
	}
	return sides, mode, modeDisplay, crit, daggerCrit, explode, nil
}

func doubleDiceCounts(expr string) string {
	return diceTermForDoubleRe.ReplaceAllStringFunc(expr, func(term string) string {
		m := diceTermForDoubleRe.FindStringSubmatch(term)
		if len(m) != 3 {
			return term
		}
		count := 1
		if strings.TrimSpace(m[1]) != "" {
			v, err := strconv.Atoi(strings.TrimSpace(m[1]))
			if err != nil || v <= 0 {
				return term
			}
			count = v
		}
		return fmt.Sprintf("%dd%s", count*2, m[2])
	})
}

func daggerheartCriticalExpr(expr string) (string, bool) {
	loc := diceTermRe.FindStringSubmatchIndex(expr)
	if len(loc) != 6 {
		return "", false
	}
	count := 1
	if loc[2] >= 0 && loc[3] >= 0 {
		countStr := strings.TrimSpace(expr[loc[2]:loc[3]])
		if countStr != "" {
			v, err := strconv.Atoi(countStr)
			if err != nil || v <= 0 {
				return "", false
			}
			count = v
		}
	}
	sidesSpec := strings.TrimSpace(expr[loc[4]:loc[5]])
	sides, _, _, _, _, _, err := parseDiceSidesSpec(sidesSpec)
	if err != nil {
		return "", false
	}
	bonus := count * sides
	if bonus <= 0 {
		return "", false
	}
	return strings.TrimSpace(expr) + "+" + strconv.Itoa(bonus), true
}
