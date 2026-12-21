//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
// Optdigits centroids derived from Alpaydin and Kaynak (1998), CC BY 4.0.
package main

import (
	_ "embed"
	"errors"
	"fmt"
	"io"
	"strings"
)

//go:embed models/optdigits.v14
var digitData string

//go:embed models/digit.zm
var digitSource string

const digitCredit = "Optdigits by E. Alpaydin and C. Kaynak (1998), UCI, CC BY 4.0. Training pixels centered and clustered. https://doi.org/10.24432/C50P49"
const digitHelp = `ZMath Q | Handwritten digits
  zmath q digit         Read a sample grid using the built-in classifier
  zmath q digit --code  See how the ZMath classifier works

To draw a digit, supply eight rows of eight characters after digit.
Use . for blank, + for half strength, and # for solid ink.
In PowerShell or a system shell, put each row in double quotes.
Inside the ZMath terminal use :q digit and unquoted rows.

  :q digit ..####.. .##..##. .#....#. .#....#. .#....#. .#....#. .##..##. ..####..

This local CPU model chooses the closest of 80 learned centers.
It always picks a digit, so arbitrary grids can give incorrect answers.
`

// Read exactly 80x64 packed words. Reject unknown codes before inference.
func digitWords(data string) ([]int64, error) {
	if len(data) != 8960 {
		return nil, errors.New("wrong size for packed digit weights")
	}
	words := make([]int64, 0, 5120)
	var pending uint32
	var bits uint
	for i := 0; i < len(data); i++ {
		pending = pending<<8 | uint32(data[i])
		bits += 8
		if bits >= 14 {
			bits -= 14
			word := int64((pending >> bits) & 16383)
			if decodeWord(word) < 0 {
				return nil, errors.New("invalid V14 digit weight")
			}
			words = append(words, word)
		}
	}
	return words, nil
}
func runDigit(out io.Writer, rows []string) error {
	if len(rows) == 1 && rows[0] == "--code" {
		fmt.Fprint(out, digitSource)
		return nil
	}
	if len(rows) == 1 && (rows[0] == "--help" || rows[0] == "help") {
		fmt.Fprint(out, digitHelp)
		fmt.Fprintln(out, digitCredit)
		return nil
	}
	if len(rows) == 0 {
		rows = []string{"..####..", ".##..##.", ".#....#.", ".#....#.", ".#....#.", ".#....#.", ".##..##.", "..####.."}
	}
	if len(rows) != 8 {
		return errors.New("supply eight rows of eight characters or try digit --help")
	}
	input := make([]int64, 0, 64)
	ink := false
	for _, row := range rows {
		if len(row) != 8 {
			return errors.New("each row needs eight characters")
		}
		for _, ch := range row {
			switch ch {
			case '.':
				input = append(input, codewords[24])
			case '+':
				input = append(input, codewords[0])
				ink = true
			case '#':
				input = append(input, codewords[8])
				ink = true
			default:
				return errors.New("draw with . for blank, + for half and # for ink")
			}
		}
	}
	if !ink {
		return errors.New("the grid is blank, add some ink")
	}
	weights, err := digitWords(digitData)
	if err != nil {
		return err
	}
	p, err := compile(digitSource, "zm")
	if err != nil {
		return err
	}
	m, result, err := executeWithVectors(p, p.find("main"), []int64{0, 1}, [][]int64{input, weights}, DefaultBudget)
	if err != nil {
		return err
	}
	fmt.Fprintln(out, "ZMath Q | Offline digit classifier | Four simulated lanes")
	fmt.Fprintln(out, strings.Join(rows, "\n"))
	fmt.Fprintln(out, "Predicted digit", result)
	fmt.Fprintf(out, "%d V14 products | %d modeled cycles | CPU only\n", m.auto.words, m.auto.cycles)
	fmt.Fprintln(out, "Try digit --help to draw your own. The classifier can make mistakes.")
	fmt.Fprintln(out, digitCredit)
	return nil
}
