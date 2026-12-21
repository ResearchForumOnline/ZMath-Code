// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Angles are numbers in radians or signed pi with an optional divisor.
// Never splice unchecked fragments of circuit text into ZMath source.
func qAngle(s string) (string, bool) {
	var x float64
	var err error
	if len(s) > 48 {
		return "", false
	}
	if s == "pi" || s == "-pi" || strings.HasPrefix(s, "pi/") || strings.HasPrefix(s, "-pi/") {
		x = math.Pi
		if s[0] == '-' {
			x = -x
		}
		if _, part, ok := strings.Cut(s, "/"); ok {
			d, e := strconv.Atoi(part)
			if e != nil || d < 1 {
				return "", false
			}
			x /= float64(d)
		}
	} else {
		x, err = strconv.ParseFloat(s, 64)
	}
	if err != nil || math.IsNaN(x) || math.IsInf(x, 0) {
		return "", false
	}
	value := strconv.FormatFloat(x, 'f', -1, 64)
	if len(value) > 48 {
		return "", false
	}
	if !strings.Contains(value, ".") {
		value += ".0"
	}
	return value, true
}

func qWord(parts []string) (string, bool) {
	switch len(parts) {
	case 1:
		n, e := strconv.Atoi(parts[0])
		if e == nil && n >= 0 && n < 32 {
			return fmt.Sprintf("z5(%d)", n), true
		}
	case 2:
		for _, pair := range phases {
			if parts[0] == phaseNames[pair[0]] && parts[1] == phaseNames[pair[1]] {
				return fmt.Sprintf("pair(%d,%d)", pair[0], pair[1]), true
			}
		}
	}
	return "", false
}

// Compile the circuit to ordinary ZMath. Its source, bytecode and native
// executions share the same simulator, input limits and accounting.
func quantumSource(src string) (string, error) {
	if len(src) > maxSource {
		return "", fmt.Errorf("circuit exceeds source limit")
	}
	var gates strings.Builder
	emit := func(s string, args ...any) { fmt.Fprintf(&gates, "    "+s+"\n", args...) }
	width, declared := 0, 0
	shots, seed := 1024, 42
	var hasShots, hasSeed, exact, words bool
	for line, text := range strings.Split(src, "\n") {
		text, _, _ = strings.Cut(text, "#")
		for _, part := range strings.Split(text, ";") {
			tokens := strings.Fields(part)
			if len(tokens) == 0 {
				continue
			}
			fail := func(msg string) (string, error) { return "", fmt.Errorf("circuit line %d: %s", line+1, msg) }
			op, a := strings.ToLower(tokens[0]), tokens[1:]
			number := func(lo, hi int) (int, bool) {
				if len(a) != 1 {
					return 0, false
				}
				n, e := strconv.Atoi(a[0])
				return n, e == nil && n >= lo && n <= hi
			}
			switch op {
			case "qubits":
				n, ok := number(1, maxQubits)
				if !ok || declared != 0 || width > 0 {
					return fail("put qubits 1 through 14 once, before the gates")
				}
				declared = n
				continue
			case "shots":
				n, ok := number(1, 1000000)
				if !ok || hasShots || exact {
					return fail("choose shots 1 through 1000000 once, or use probs")
				}
				shots, hasShots = n, true
				continue
			case "seed":
				n, ok := number(0, 2147483647)
				if !ok || hasSeed || exact {
					return fail("choose one seed from 0 through 2147483647 for sampling")
				}
				seed, hasSeed = n, true
				continue
			case "probs":
				if len(a) != 0 || exact || hasShots || hasSeed {
					return fail("use probs alone for probabilities, without shots or seed")
				}
				exact = true
				continue
			case "v14":
				if len(a) != 0 || words {
					return fail("use v14 once to label outcomes up to five qubits")
				}
				words = true
				continue
			case "ghz":
				n, ok := number(2, maxQubits)
				if !ok || declared > 0 && n > declared {
					return fail("ghz needs a width of 2 through 14 within the register")
				}
				width = max(width, n)
				emit("h(0)")
				for j := 1; j < n; j++ {
					emit("cx(0,%d)", j)
				}
			default:
				count := 1
				switch op {
				case "h", "x", "z", "s", "t":
					if len(a) != 1 {
						return fail("expected one qubit index")
					}
				case "bell", "cx", "cz", "swap":
					count = 2
					if op == "bell" && len(a) == 0 {
						a = []string{"0", "1"}
					}
					if len(a) != 2 {
						return fail("expected two different qubit indexes")
					}
				case "rx", "ry", "rz":
					if len(a) != 2 {
						return fail("expected qubit and radians, for example ry 0 pi/2")
					}
				case "zry", "mirror":
					if len(a) < 2 || len(a) > 3 {
						return fail("expected qubit and V14 value or phase pair")
					}
				default:
					return fail("unknown instruction, try h 0 or bell")
				}
				var bits [2]int
				for j := 0; j < count; j++ {
					b, e := strconv.Atoi(a[j])
					if e != nil || b < 0 || b >= maxQubits || declared > 0 && b >= declared {
						return fail("qubit outside the register, indexes start at zero")
					}
					bits[j] = b
					width = max(width, b+1)
				}
				i, j := bits[0], bits[1]
				if count == 2 && i == j {
					return fail("the two qubits must differ")
				}
				switch op {
				case "x", "z", "h":
					emit("%s(%d)", op, i)
				case "s":
					emit("rz(%d,pi/2.0)", i)
				case "t":
					emit("rz(%d,pi/4.0)", i)
				case "cx", "cz":
					emit("%s(%d,%d)", op, i, j)
				case "bell":
					emit("h(%d)", i)
					emit("cx(%d,%d)", i, j)
				case "swap":
					emit("cx(%d,%d)", i, j)
					emit("cx(%d,%d)", j, i)
					emit("cx(%d,%d)", i, j)
				case "rx", "ry", "rz":
					angle, ok := qAngle(a[1])
					if !ok {
						return fail("use finite radians, pi or a fraction such as -pi/4")
					}
					if op == "rx" {
						emit("h(%d)", i)
						emit("rz(%d,%s)", i, angle)
						emit("h(%d)", i)
					} else {
						emit("%s(%d,%s)", op, i, angle)
					}
				case "zry", "mirror":
					word, ok := qWord(a[1:])
					if !ok {
						return fail("use a value 0 through 31 or a valid pair of the six phase names")
					}
					if op == "mirror" {
						word = "~" + word
					}
					emit("ry(%d, (pi/32.0)*(2*value5(%s)-31))", i, word)
				}
			}
			if gates.Len() > maxSource/2 {
				return fail("circuit expands past the compiler limit")
			}
		}
	}
	width = max(width, declared)
	if width == 0 {
		return "", fmt.Errorf("start with a gate or qubits 2")
	}
	if words && width > 5 {
		return "", fmt.Errorf("one V14 word labels at most five qubits")
	}
	var srcOut strings.Builder
	fmt.Fprintf(&srcOut, "fn main():\n    qinit(%d)\n", width)
	srcOut.WriteString(gates.String())
	fmt.Fprintf(&srcOut, "    print(\"ZMath Q | CPU simulation | qubits\", %d, \"| gates\", gates())\n", width)
	if !exact {
		fmt.Fprintf(&srcOut, "    let counts = qsample(%d,%d)\n    print(\"Simulated shots\", %d, \"| seed\", %d)\n", shots, seed, shots, seed)
	} else {
		srcOut.WriteString("    print(\"State probabilities above 1e-14\")\n")
	}
	fmt.Fprintf(&srcOut, "    let found = 0\n    for state in range(%d):\n", 1<<width)
	if exact {
		srcOut.WriteString("        let reading = prob(state)\n        if reading > 0.00000000000001:\n")
	} else {
		srcOut.WriteString("        let reading = counts[state]\n        if reading > 0:\n")
	}
	srcOut.WriteString("            found += 1\n            if found <= 64:\n")
	fmt.Fprintf(&srcOut, "                for k in range(%d):\n                    print!((state >> (%d-k)) & 1)\n", width, width-1)
	srcOut.WriteString("                print(\"  \", reading)\n")
	if words {
		srcOut.WriteString("                showword(v14(state))\n")
	}
	srcOut.WriteString("    if found > 64:\n        print(\"Additional states omitted\", found-64)\n")
	return srcOut.String(), nil
}
