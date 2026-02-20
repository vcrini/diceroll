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
	sum := 0
	critEnabledOnFirstDice := false
	critTriggered := false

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
		if i := strings.IndexAny(token, "dD"); i >= 0 {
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
			sides, mode, critSuffix, convErr := parseDiceSidesSpec(sidesStr)
			if convErr != nil {
				return 0, "", fmt.Errorf("facce non valide: %q", sidesStr)
			}
			if termIndex == 0 && critSuffix {
				critEnabledOnFirstDice = true
			}
			if count > 1000 || sides > 100000 {
				return 0, "", errors.New("limite dadi superato")
			}
			rolls := make([]string, 0, count)
			termTotal := 0
			for i := 0; i < count; i++ {
				if mode == 0 {
					r := rand.Intn(sides) + 1
					termTotal += r
					rolls = append(rolls, strconv.Itoa(r))
					if termIndex == 0 && critSuffix && r == sides {
						critTriggered = true
					}
					continue
				}
				r1 := rand.Intn(sides) + 1
				r2 := rand.Intn(sides) + 1
				chosen := ChooseMode(mode, r1, r2)
				termTotal += chosen
				rolls = append(rolls, fmt.Sprintf("%d|%d->%d", r1, r2, chosen))
				if termIndex == 0 && critSuffix && chosen == sides {
					critTriggered = true
				}
			}
			sum += sign * termTotal
			modeSuffix := ""
			if mode != 0 {
				modeSuffix = string(mode)
			}
			critSuffixStr := ""
			if critSuffix {
				critSuffixStr = "c"
			}
			termPiece := fmt.Sprintf("%dd%d%s%s(%s)", count, sides, modeSuffix, critSuffixStr, strings.Join(rolls, "+"))
			if sign < 0 {
				termPiece = "-" + termPiece
			}
			pieces = append(pieces, termPiece)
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
	if hasCheck {
		success := final > checkTarget
		if checkInclusive {
			success = final >= checkTarget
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
					successExpr = doubleDiceCounts(successExpr)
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

func ChooseMode(mode byte, a int, b int) int {
	switch mode {
	case 'v':
		if a >= b {
			return a
		}
		return b
	case 's':
		if a <= b {
			return a
		}
		return b
	default:
		return a
	}
}

func parseDiceSidesSpec(spec string) (sides int, mode byte, crit bool, err error) {
	m := regexp.MustCompile(`^(\d+)([a-zA-Z]*)$`).FindStringSubmatch(spec)
	if len(m) != 3 {
		return 0, 0, false, errors.New("invalid sides spec")
	}
	sides, err = strconv.Atoi(m[1])
	if err != nil || sides <= 0 {
		return 0, 0, false, errors.New("invalid sides")
	}
	suffix := strings.ToLower(strings.TrimSpace(m[2]))
	for _, ch := range suffix {
		switch ch {
		case 'v':
			if mode != 0 {
				return 0, 0, false, errors.New("mode duplicate")
			}
			mode = 'v'
		case 's':
			if mode != 0 {
				return 0, 0, false, errors.New("mode duplicate")
			}
			mode = 's'
		case 'c':
			crit = true
		default:
			return 0, 0, false, errors.New("unknown suffix")
		}
	}
	return sides, mode, crit, nil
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
