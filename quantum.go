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

func phaseIndex(label string) int {
	for i, name := range phaseNames {
		if label == name || label == strings.ReplaceAll(name, "−", "-") {
			return i
		}
	}
	return -1
}

func qWord(parts []string) (string, int, bool) {
	switch len(parts) {
	case 1:
		n, e := strconv.Atoi(parts[0])
		if e == nil && n >= 0 && n < 32 {
			return fmt.Sprintf("z5(%d)", n), n, true
		}
	case 2:
		a, b := phaseIndex(parts[0]), phaseIndex(parts[1])
		if a >= 0 && b >= 0 && pairWords[a][b] != 0 {
			return fmt.Sprintf("pair(%d,%d)", a, b), int(decodeWord(int64(pairWords[a][b]))), true
		}
	}
	return "", 0, false
}

// Compile the circuit to ordinary ZMath. Its source, bytecode and native
// executions share the same simulator, input limits and accounting.
func quantumSource(src string) (string, error) {
	return circuitSource(src, false)
}

// Both targets share parsing and range checks. Export never contacts a
// provider. Shots, seed, probs and V14 display are local readout options.
func circuitSource(src string, cq bool) (string, error) {
	if len(src) > maxSource {
		return "", fmt.Errorf("circuit exceeds source limit")
	}
	var gates strings.Builder
	emit := func(s string, args ...any) { fmt.Fprintf(&gates, "    "+s+"\n", args...) }
	single := func(op string, i int) {
		if cq {
			fmt.Fprintf(&gates, "%s q[%d]\n", strings.ToUpper(op), i)
		} else {
			emit("%s(%d)", op, i)
		}
	}
	controlled := func(op string, i, j int) {
		if !cq {
			emit("%s(%d,%d)", op, i, j)
			return
		}
		if op == "cx" {
			single("h", j)
		}
		fmt.Fprintf(&gates, "CZ q[%d], q[%d]\n", i, j)
		if op == "cx" {
			single("h", j)
		}
	}
	rotate := func(op string, i int, radians string) {
		if cq {
			fmt.Fprintf(&gates, "R%s(%s) q[%d]\n", op[1:], radians, i)
		} else if op == "rx" {
			single("h", i)
			emit("rz(%d,%s)", i, radians)
			single("h", i)
		} else {
			emit("%s(%d,%s)", op, i, radians)
		}
	}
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
			case "barrier":
				if len(a) != 0 || max(width, declared) == 0 {
					return fail("use barrier after a gate or register declaration")
				}
				if cq {
					gates.WriteString("barrier q\n")
				}
			case "ghz":
				n, ok := number(2, maxQubits)
				if !ok || declared > 0 && n > declared {
					return fail("ghz needs a width of 2 through 14 within the register")
				}
				width = max(width, n)
				single("h", 0)
				for j := 1; j < n; j++ {
					controlled("cx", 0, j)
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
				case "orient", "unorient":
					if len(a) != 2 || phaseIndex(a[1]) < 0 {
						return fail("expected qubit and one of the six phase names")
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
					single(op, i)
				case "s", "t":
					if cq {
						single(op, i)
					} else if op == "s" {
						emit("rz(%d,pi/2.0)", i)
					} else {
						emit("rz(%d,pi/4.0)", i)
					}
				case "cx", "cz":
					controlled(op, i, j)
				case "bell":
					single("h", i)
					controlled("cx", i, j)
				case "swap":
					controlled("cx", i, j)
					controlled("cx", j, i)
					controlled("cx", i, j)
				case "orient", "unorient":
					// Rotate +Z to a signed axis, or apply the inverse.
					// Neither instruction resets or measures the qubit.
					p := phaseIndex(a[1])
					if p == 5 {
						single("x", i)
					} else if p < 4 {
						angle := "pi/2"
						if (p == 1 || p == 2) != (op == "unorient") {
							angle = "-pi/2"
						}
						radians, _ := qAngle(angle)
						rotate([2]string{"ry", "rx"}[p/2], i, radians)
					}
				case "rx", "ry", "rz":
					angle, ok := qAngle(a[1])
					if !ok {
						return fail("use finite radians, pi or a fraction such as -pi/4")
					}
					rotate(op, i, angle)
				case "zry", "mirror":
					word, payload, ok := qWord(a[1:])
					if !ok {
						return fail("use a value 0 through 31 or a valid pair of the six phase names")
					}
					if op == "mirror" {
						word = "~" + word
						payload = 31 - payload
					}
					if cq {
						rotate("ry", i, strconv.FormatFloat(math.Pi/32*float64(2*payload-31), 'f', -1, 64))
					} else {
						emit("ry(%d, (pi/32.0)*(2*value5(%s)-31))", i, word)
					}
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
	if cq {
		return fmt.Sprintf("version 3.0\nqubit[%d] q\nbit[%d] b\n%sb = measure q\n", width, width, gates.String()), nil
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
