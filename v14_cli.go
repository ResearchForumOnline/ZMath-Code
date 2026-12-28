//go:build !js

package main

import (
	_ "embed"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const (
	twos5Tag    = "zmath-twos5"
	offset16Tag = "zchip-offset16"
	v14Guide    = `Signed V14 tools
  zmath v14 encode -7                    Show both encodings for a value in -16..15
  zmath v14 inspect 3629                 Read a decimal word or 0b plus exactly 14 bits
  zmath v14 convert zmath-twos5 7257     Convert a ZMath word to ZChip
  zmath v14 convert zchip-offset16 9114  Convert a ZChip word to ZMath
  zmath v14 check                        Verify the codebook, conversions and products
  zmath v14 source                       Print the standalone ZMath verification program

Add --json after encode, inspect, convert or check for machine-readable output.
A word alone cannot identify its signed convention. Invalid words are rejected.
Use zmath pkg add std:zchip_signed to pin the offline library in a project.
`
)

//go:embed tools/v14/check.zm
var v14Check string

//go:embed data/vocabulary.csv
var v14Vocabulary string

func v14Source() (string, error) {
	lib, err := signedFiles.ReadFile("examples/zchip_signed/lib.zm")
	return string(lib) + "\n" + v14Check, err
}

func checkVocabulary(source string) error {
	rows, err := csv.NewReader(strings.NewReader(source)).ReadAll()
	if err != nil || len(rows) != len(codewords)+1 || len(rows[0]) <= 9 || rows[0][9] != "V14" {
		return errors.New("invalid embedded V14 vocabulary")
	}
	for i, row := range rows[1:] {
		word := describeWord(int64(i))
		if row[0] != strconv.Itoa(i) || row[9] != fmt.Sprintf("%014b", word.Raw14) ||
			row[2] != word.Symbols[0] || row[3] != word.Symbols[1] {
			return fmt.Errorf("V14 vocabulary mismatch for payload %d", i)
		}
	}
	return nil
}

func v14Raw(text string) (int64, error) {
	base := 10
	if strings.HasPrefix(text, "0b") || strings.HasPrefix(text, "0B") {
		text, base = text[2:], 2
		if len(text) != 14 {
			return 0, errors.New("binary V14 words need exactly 14 bits after 0b")
		}
	}
	raw, err := strconv.ParseUint(text, base, 14)
	if err != nil {
		return 0, errors.New("use decimal 0..16383 or 0b followed by 14 bits")
	}
	return int64(raw), nil
}

func v14CLI(args []string, out io.Writer) error {
	if len(args) == 0 || len(args) == 1 && (args[0] == "help" || args[0] == "--help") {
		_, err := io.WriteString(out, v14Guide)
		return err
	}
	if len(args) == 1 && args[0] == "source" {
		source, err := v14Source()
		if err != nil {
			return err
		}
		_, err = io.WriteString(out, source)
		return err
	}
	asJSON := args[len(args)-1] == "--json"
	if asJSON {
		args = args[:len(args)-1]
	}
	result, text, err := v14Result(args)
	if asJSON {
		if err != nil {
			result = obj{"ok": false, "error": err.Error()}
		}
		if writeErr := json.NewEncoder(out).Encode(result); writeErr != nil {
			return writeErr
		}
	} else if err == nil {
		_, err = fmt.Fprintln(out, text)
	}
	return err
}

func v14Result(args []string) (obj, string, error) {
	usage := errors.New("use zmath v14 help for supported commands")
	if len(args) == 0 {
		return nil, "", usage
	}
	source, err := v14Source()
	if err != nil {
		return nil, "", err
	}
	p, err := compile(source, "zm")
	if err != nil {
		return nil, "", err
	}
	if len(args) == 1 && args[0] == "check" {
		if err := checkVocabulary(v14Vocabulary); err != nil {
			return nil, "", err
		}
		r := invoke(p, "main", nil, DefaultBudget)
		if !r.OK || r.Value != int64(32) {
			return nil, "", fmt.Errorf("V14 self-check failed at line %d: %s", r.Line, r.Error)
		}
		return obj{"ok": true, "action": "check", "valid": r.Value, "invalid": 16352, "products": 1024},
			"Passed. 32 primary words, 16352 rejected patterns, 1024 signed products and repeated mixed dot products.", nil
	}
	// Execute the same ZMath functions exposed to projects. A VM failure or
	// invalid conversion aborts the command before any partial result is printed.
	call := func(name string, x int64) int64 {
		if err != nil {
			return 0
		}
		r := invoke(p, name, []string{strconv.FormatInt(x, 10)}, DefaultBudget)
		value, ok := r.Value.(int64)
		if !r.OK || !ok {
			err = fmt.Errorf("V14 %s failed: %s", name, r.Error)
		}
		return value
	}
	bits := func(raw int64) string { return fmt.Sprintf("0b%014b", raw) }
	word := func(raw int64) obj { return obj{"raw14": raw, "bits": bits(raw)} }
	if len(args) == 2 && args[0] == "encode" {
		x, parseErr := strconv.ParseInt(args[1], 10, 5)
		if parseErr != nil {
			return nil, "", errors.New("encode expects a signed decimal integer from -16 through 15")
		}
		a, b := call("v14_pack", x), call("pack_offset16", x)
		return obj{"ok": true, "action": "encode", "value": x, twos5Tag: word(a), offset16Tag: word(b)},
			fmt.Sprintf("%d\n%s   %d (%s)\n%s %d (%s)", x, twos5Tag, a, bits(a), offset16Tag, b, bits(b)), err
	}
	if !(len(args) == 2 && args[0] == "inspect" || len(args) == 3 && args[0] == "convert") {
		return nil, "", usage
	}
	raw, err := v14Raw(args[len(args)-1])
	if err != nil {
		return nil, "", err
	}
	converted := call("to_offset16", raw)
	if err != nil {
		return nil, "", err
	}
	if converted == -1 {
		return nil, "", fmt.Errorf("%d is not a primary V14 word", raw)
	}
	if args[0] == "inspect" {
		payload := call("v14_payload", raw)
		a, b := call("v14_signed", raw), call("signed_offset16", raw)
		return obj{"ok": true, "action": "inspect", "word": word(raw), "payload": payload,
				twos5Tag: a, offset16Tag: b, "exchanged": word(converted)},
			fmt.Sprintf("%d (%s) carries payload %d\n%s reads %d\n%s reads %d\nExchanged word %d (%s)",
				raw, bits(raw), payload, twos5Tag, a, offset16Tag, b, converted, bits(converted)), err
	}
	from, to, reader := args[1], offset16Tag, "v14_signed"
	if from == offset16Tag {
		to, reader = twos5Tag, "signed_offset16"
		converted = call("from_offset16", raw)
	} else if from != twos5Tag {
		return nil, "", errors.New("specify the source convention zmath-twos5 or zchip-offset16")
	}
	value := call(reader, raw)
	return obj{"ok": true, "action": "convert", "from": from, "to": to, "value": value,
			"input": word(raw), "output": word(converted)},
		fmt.Sprintf("%s %d -> %s %d (%s) preserves %d", from, raw, to, converted, bits(converted), value), err
}
