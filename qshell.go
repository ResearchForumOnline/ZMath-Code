//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bufio"
	"fmt"
	"io"
	"path/filepath"
	"strings"
)

const circuitTips = `ZMath Q | Circuit terminal | Local CPU simulation

Type bell and press Enter. Each valid line extends and reruns your circuit.
Then try v14 to label outcomes or probs for probabilities.
Type reset before trying a new example.

  h 0              Put qubit 0 into a superposition
  cx 0 1           Control qubit 1 from qubit 0
  ghz 3            Prepare a three-qubit example from zero
  zry 0 7          Rotate using the V14 value 7
  mirror 0 7       Apply its inverse
  orient 0 −0      Rotate +Z to the +X direction
  unorient 0 0     Rotate the +Y direction back to +Z
  shots 2048       Request a simulated histogram
  digit            Run the offline classifier separately
  show   code      See your circuit or its ZMath translation
  run    undo      Replay or remove the last entry
  save name.zq     Save a new circuit without replacing a file
  reset  exit      Clear the draft or leave the terminal

A new circuit starts in the all-zero state. Each replay starts over.
Use either probs or shots in a circuit. The default seed is 42.
`

func circuitShell(input io.Reader, output io.Writer) error {
	in := bufio.NewScanner(input)
	in.Buffer(make([]byte, 4096), maxSource+1)
	var entries []string
	fmt.Fprint(output, circuitTips)
	for {
		fmt.Fprint(output, "q> ")
		if !in.Scan() {
			return in.Err()
		}
		line := strings.TrimSpace(in.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cmd, arg, _ := strings.Cut(line, " ")
		arg = strings.TrimSpace(arg)
		switch strings.ToLower(cmd) {
		case "exit", "quit":
			return nil
		case "help", "?":
			fmt.Fprint(output, circuitTips)
			continue
		case "digit":
			if err := runDigit(output, strings.Fields(arg)); err != nil {
				fmt.Fprintln(output, err)
			}
			continue
		case "reset":
			entries = nil
			fmt.Fprintln(output, "Ready for a new circuit.")
			continue
		case "undo", "code", "show", "save", "run":
			if len(entries) == 0 {
				fmt.Fprintln(output, "Empty circuit. Try bell.")
				continue
			}
			source := strings.Join(entries, "\n") + "\n"
			switch strings.ToLower(cmd) {
			case "undo":
				entries = entries[:len(entries)-1]
				fmt.Fprintln(output, "Removed one entry. Type run to replay.")
			case "show":
				fmt.Fprint(output, source)
			case "code":
				generated, err := quantumSource(source)
				if err != nil {
					return err
				}
				fmt.Fprint(output, generated)
			case "save":
				if arg == "" {
					arg = "circuit.zq"
				}
				if !strings.EqualFold(filepath.Ext(arg), ".zq") {
					fmt.Fprintln(output, "Choose a new name ending in .zq.")
					continue
				}
				if err := writeNew(arg, []byte(source), 0644); err != nil {
					fmt.Fprintln(output, "Could not save.", err)
				} else {
					fmt.Fprintln(output, "Saved", arg)
				}
			case "run":
				r := process(request{Action: "run", Language: "zq", Source: source}, DefaultBudget)
				if !r.OK {
					fmt.Fprintln(output, r.Error)
				} else {
					fmt.Fprint(output, r.Output)
				}
			}
			continue
		}
		proposed := append(entries, line)
		text := strings.Join(proposed, "\n") + "\n"
		r := process(request{Action: "run", Language: "zq", Source: text}, DefaultBudget)
		if !r.OK {
			fmt.Fprintln(output, "Draft unchanged.", r.Error)
			continue
		}
		entries = proposed
		fmt.Fprint(output, r.Output)
	}
}
