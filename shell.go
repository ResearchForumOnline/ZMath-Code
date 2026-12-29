//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const quickStart = `ZMath Code | Your first minute

  1. At the PowerShell or terminal prompt, type  zmath shell
  2. When you see zmath>, type  2 + 3  and press Enter. You should see 5.
  3. Now try these, one line at a time.

       let score = 7
       score * 6
       print("I made this!")

  4. Type  show  to see your program. Type  save game.zm  to keep it.
  5. Type  exit  to leave. At the original prompt, try  zmath run game.zm

Use zmath learn for guided examples or zmath studio for a visual editor.
No account, API key or server is needed for these steps.
`

const shellHelp = `You are inside ZMath. Press Enter after each example.

  5 * 8               Calculate an answer
  print("Hello!")     Show a message
  let score = 10      Remember a number, then try score + 1
  learn               Start five short lessons
  next                Show the next lesson
  help loops          Make something repeat
  help zba            Try the six-symbol system
  :q                  Try automatic V14 lanes and two simulated qubits
  :q digit            Recognize a digit with the built-in classifier
  show                See the .zm program you have built
  run                 Replay your program from the start
  undo                Take back the last successful entry
  save game.zm        Save a new file in the current folder
  folder              Show where a new file will go
  reset               Clear your practice program, keeping saved files
  help projects       Make a website, an app or a simulated chip
  exit                Leave ZMath and discard unsaved work

Type the code only. Leave out the zmath> prompt. Use PowerShell or your
usual terminal for zmath run FILE.zm, zmath studio or zmath ssh.
`

const projectHelp = `Starter projects

For the easiest start, open ZMath Code Studio, choose a project and click Run.
In the ZMath terminal type exit first. Then use PowerShell or a system shell.

  zmath studio                Open the visual editor
  zmath new game my-run       Make a two-track arcade game
  zmath new racer my-flight   Make a native 3D racer for Windows
  zmath native-game my-flight -o Aster.exe
  zmath new design my-vase    Edit a solid mesh and export STL or OBJ
  zmath new geometry my-kit   Use camera, projection and collision math
  zmath play my-run           Edit orbit.zm, save and reload your browser
  zmath bundle my-run -o run.html
  zmath new website my-site   Create a website in a new folder
  zmath serve my-site         See the website in your browser
  zmath new app my-app        Create a paint calculator
  zmath run my-app/main.zm 36 2
  zmath new chip my-chip      Create a CPU simulation
  zmath run my-chip/main.zm

Use a different folder name if one already exists. Press Ctrl+C to stop Studio.
`

const qGuide = `ZMath Q | Local CPU simulator

  zmath q           Check all four pairs of bits
  zmath q shell     Enter the circuit terminal
  zmath q bell      Run a Bell circuit locally
  zmath q "h 0; cx 0 1; shots 512"    Write a circuit on one line
  zmath q program.zq    Run your own circuit file
  zmath q "zry 0 7; mirror 0 7; probs"    Try a V14 inverse
  zmath import program.zq    Inspect its compiled ZMath source
  zmath q 1 0       Predict whether two bits differ
  zmath q --code    See the complete ZMath source
  zmath q digit     Read a digit with trained V14 weights
  zmath q digit --help    Draw your own digit
  zmath profile FILE.zm   Inspect the simulation used by your own program

Inside the ZMath terminal, use :q or :q 1 0. Your draft stays unchanged.
The program maps two bits to a simulated circuit and uses hand-set weights.
Ordinary dot and V14 zdot automatically use four private arithmetic lanes.
`

func runQ(out io.Writer, args []string) error {
	if len(args) > 0 && args[0] == "digit" {
		return runDigit(out, args[1:])
	}
	source := resource("examples/automatic.zm")
	if len(args) == 1 {
		switch args[0] {
		case "--help", "help", "-h":
			fmt.Fprint(out, qGuide)
			return nil
		case "--code":
			fmt.Fprint(out, source)
			return nil
		}
	}
	if len(args) > 0 && !(len(args) == 2 && (args[0] == "0" || args[0] == "1")) {
		src, e := quantumSource(strings.Join(args, " "))
		if e != nil {
			return e
		}
		res := processZM(request{Action: "run", Source: src}, DefaultBudget)
		if !res.OK {
			return errors.New(res.Error)
		}
		fmt.Fprint(out, res.Output)
		return nil
	}
	entry := "main"
	var values []int64
	if len(args) != 0 {
		if len(args) != 2 || (args[0] != "0" && args[0] != "1") || (args[1] != "0" && args[1] != "1") {
			return errors.New("choose two bits, for example 1 0, or leave both out to try all four pairs")
		}
		entry = "predict"
		values = []int64{int64(args[0][0] - '0'), int64(args[1][0] - '0')}
	}
	program, e := compile(source, "zm")
	if e != nil {
		return e
	}
	m, answer, e := execute(program, program.find(entry), values, DefaultBudget)
	if e != nil {
		return e
	}
	if len(values) == 2 && answer != values[0]^values[1] {
		return errors.New("simulation disagrees with XOR")
	}
	fmt.Fprintln(out, "ZMath Q | CPU simulation | 2 qubits | 4 automatic lanes")
	fmt.Fprint(out, m.out.String())
	fmt.Fprintf(out, "%d V14 products | %d modeled cycles | %d simulated gates\n", m.auto.words, m.auto.cycles, m.gates)
	fmt.Fprintln(out, "The hand-set classifier predicts 1 when the bits differ. Try the digit command for a trained example.")
	return nil
}

func helpTopic(topic string) string {
	switch strings.ToLower(topic) {
	case "shell", "repl", "terminal", "":
		return shellHelp
	case "guide", "start", "learn", "beginner":
		return quickStart
	case "debug", "profile":
		return debugGuide
	case "pkg", "package", "packages":
		return pkgGuide
	case "v14":
		return v14Guide
	case "ssh":
		return sshHelp
	case "new", "studio", "projects", "website", "app", "chip", "game", "design", "play", "bundle":
		return projectHelp
	case "q", ":q":
		return qGuide
	case "zba", "words", "word":
		return "ZBA means Zero Boundary Algebra. Try these in the ZMath terminal.\n  z5(1)              See the word for 1\n  ~z5(1)             See its mirror\n  value5(~z5(1))     Read the mirror as 30\nUse whole numbers from 0 to 31.\n"
	case "loops", "for", "loop", "if":
		return "Type each line below. For a block, the prompt adds the first indent.\nPress Enter on an empty line to finish. Use cancel to abandon a block.\n\n  for i in range(3):\n  print(i)\n\nExpect 0, 1 and 2 on separate lines.\n"
	case "save", "run", "check", "build":
		return "At zmath> type  save game.zm  then  exit\nIn PowerShell or a system terminal, from the same folder, try\n  zmath check game.zm\n  zmath run game.zm\n  zmath build game.zm -o game.zmb\n  zmath run game.zmb\n"
	default:
		return "Try help shell, help loops, help save, help projects, help zba or help ssh.\n"
	}
}

var lessons = []struct{ title, code, task string }{
	{"Do some maths", "2 + 3", "Try 6 * 7. The star means multiply."},
	{"Say hello", `print("Hello!")`, `Put your own words between the double quotes. Try print("Hi Sam!").`},
	{"Remember a number", "let stars = 6\nprint(stars * 7)", "Try let points = 5 then points + 2 on the next line."},
	{"Repeat a step", "for i in range(3):\n    print(i)", "Type help loops to try a repeat yourself. Counting starts at zero."},
	{"Make a mirror", "print(value5(~z5(1)))", "Try value5(~z5(2)). What do you think the answer will be?"},
}

// Entries are complete statements in one ordinary .zm file. Each edit is
// recompiled into a fresh bounded VM. A failed edit cannot corrupt the draft.
type shellState struct {
	out     io.Writer
	entries []string
	output  string
	lesson  int
}

func shellSource(entries []string) string {
	var b strings.Builder
	b.WriteString("fn main():\n")
	for _, entry := range entries {
		for _, line := range strings.Split(entry, "\n") {
			b.WriteString("    ")
			b.WriteString(line)
			b.WriteByte('\n')
		}
	}
	return b.String()
}
func shellEval(entries []string) reply {
	src := shellSource(entries)
	if len(src) > maxSource {
		return negative(errors.New("this session has reached 1 MiB, save your work and reset"))
	}
	return processZM(request{Action: "run", Source: src}, 5000000)
}
func (s *shellState) say(msg string) { fmt.Fprintln(s.out, msg) }
func (s *shellState) outputText(msg string) {
	fmt.Fprint(s.out, msg)
	if !strings.HasSuffix(msg, "\n") {
		fmt.Fprintln(s.out)
	}
}
func (s *shellState) teach(n int) {
	if n < 1 || n > len(lessons) {
		s.say("Choose learn 1 through learn 5.")
		return
	}
	l := lessons[n-1]
	s.lesson = n
	code := l.code
	if n == 1 {
		code = "print(" + code + ")"
	}
	r := shellEval([]string{code})
	fmt.Fprintf(s.out, "\nLesson %d of %d   %s\n\n  %s\n\n", n, len(lessons), l.title, strings.ReplaceAll(l.code, "\n", "\n  "))
	if !r.OK {
		s.say(r.Error)
		return
	}
	s.outputText("Result\n" + r.Output)
	s.say(l.task)
	if n < len(lessons) {
		s.say("Press Enter for the next lesson. Type done to leave lessons.")
	}
	if n == len(lessons) {
		s.lesson = 0
		s.say("All five lessons complete! Type help projects to build something.")
	}
}
func shellHint(detail string) string {
	switch {
	case strings.Contains(detail, "division by zero") || strings.Contains(detail, "remainder by zero"):
		return "Choose a number other than zero on the right."
	case strings.Contains(detail, "unknown name"):
		return "Check the spelling. To remember a number, try let points = 5."
	case strings.Contains(detail, "unknown function"):
		return "Check the spelling. To show a message, try print(\"Hi!\")."
	case strings.Contains(detail, "string"):
		return "Use double quotes around your message, like print(\"Hello!\")."
	case strings.Contains(detail, "five-bit") || strings.Contains(detail, "z5"):
		return "For z5, use a whole number from 0 to 31."
	case strings.Contains(detail, "duplicate"):
		return "To change a number you already named, leave out let."
	case strings.Contains(detail, "budget"):
		return "Try fewer steps. Check whether a loop runs forever."
	default:
		return "Try 2 + 3 or type help. Use show to check earlier lines."
	}
}
func (s *shellState) edit(line string) {
	if len(s.entries) >= 4096 {
		s.say("This draft has 4096 entries. Save your work and reset.")
		return
	}
	// Expressions should show a value. Statement syntax (assignment, print,
	// loops and void functions) is tried as-is if it is not a value.
	expr := "print(" + line + ")"
	if strings.HasPrefix(line, "#") || strings.Contains(line, "\n") || strings.HasSuffix(line, ";") || strings.HasPrefix(line, "let ") || strings.HasPrefix(line, "print(") || strings.HasPrefix(line, "print!(") || strings.HasPrefix(line, "assert(") {
		expr = line
	}
	entries := append(s.entries, expr)
	r := shellEval(entries)
	if !r.OK && expr != line {
		entries[len(entries)-1] = line
		alt := shellEval(entries)
		if alt.OK || strings.HasPrefix(line, "let ") || strings.HasPrefix(line, "print") || strings.Contains(line, "=") || strings.HasPrefix(line, "assert(") {
			r = alt
		}
	}
	if !r.OK {
		s.say("Try again. " + r.Error)
		s.say(shellHint(r.Error))
		return
	}
	s.entries = entries
	added := strings.TrimPrefix(r.Output, s.output)
	s.output = r.Output
	if added == "" {
		s.say("OK")
	} else {
		s.outputText(added)
	}
}
func (s *shellState) save(path string) {
	if len(s.entries) == 0 {
		s.say("Try 2 + 3 first so there is something to save.")
		return
	}
	path = strings.TrimSpace(path)
	if len(path) >= 2 && path[0] == '"' && path[len(path)-1] == '"' {
		path = path[1 : len(path)-1]
	}
	if path == "" {
		path = "my-first.zm"
	}
	if filepath.Ext(path) == "" {
		path += ".zm"
	}
	if !strings.EqualFold(filepath.Ext(path), ".zm") {
		s.say("Choose a name ending in .zm, like game.zm.")
		return
	}
	full, err := filepath.Abs(path)
	if err == nil {
		err = writeNew(full, []byte(shellSource(s.entries)), 0644)
	}
	if os.IsExist(err) {
		s.say("That file already exists. Pick a new name, like save game2.zm.")
		return
	}
	if err != nil {
		s.say("Could not save. " + err.Error())
		return
	}
	s.say("Saved " + full)
	s.say("Run this file again with zmath run from your system terminal.")
}
func (s *shellState) line(input string) bool {
	cmd, arg, _ := strings.Cut(input, " ")
	cmd = strings.ToLower(cmd)
	arg = strings.TrimSpace(arg)
	switch cmd {
	case "exit", "quit", "bye":
		return false
	case ":q":
		if e := runQ(s.out, strings.Fields(arg)); e != nil {
			s.say(e.Error())
		}
	case "help", "?":
		fmt.Fprint(s.out, helpTopic(arg))
	case "guide":
		fmt.Fprint(s.out, quickStart)
	case "examples", "learn":
		n := 1
		if arg != "" {
			n, _ = strconv.Atoi(arg)
		}
		s.teach(n)
	case "next":
		s.teach(s.lesson + 1)
	case "done":
		s.lesson = 0
		s.say("Back to practice. Type help for ideas.")
	case "folder", "pwd":
		path, e := os.Getwd()
		if e != nil {
			s.say(e.Error())
		} else {
			s.say(path)
		}
	case "reset", "clear":
		s.entries = nil
		s.output = ""
		s.lesson = 0
		s.say("Fresh start. Your saved files are safe.")
	case "show":
		if len(s.entries) == 0 {
			s.say("Your draft is empty. Try 2 + 3.")
		} else {
			s.outputText(shellSource(s.entries))
		}
	case "save":
		s.save(arg)
	case "run":
		if arg != "" {
			fmt.Fprint(s.out, helpTopic("run"))
			break
		}
		if len(s.entries) == 0 {
			s.say("Type some code first. Try 6 * 7.")
			break
		}
		r := shellEval(s.entries)
		if !r.OK {
			s.say(r.Error)
		} else if r.Output == "" {
			s.say("OK")
		} else {
			s.outputText(r.Output)
		}
	case "undo":
		if len(s.entries) == 0 {
			s.say("Nothing to undo.")
			break
		}
		s.entries = s.entries[:len(s.entries)-1]
		s.output = ""
		if len(s.entries) > 0 {
			s.output = shellEval(s.entries).Output
		}
		s.say("Undone. Type show to see your draft.")
	case "studio", "new", "projects":
		fmt.Fprint(s.out, projectHelp)
	case "zmath", "ssh", "build", "check", "serve", "ask":
		s.say("That is a system terminal command. Save your work, type exit, then use PowerShell or your usual terminal.")
	case "fn":
		s.say("The shell already adds fn main() for you. Enter just the lines inside it. Type show to see the file.")
	default:
		s.edit(input)
	}
	return true
}

func runShell(input io.Reader, output io.Writer, learn bool) error {
	s := shellState{out: output}
	fmt.Fprintf(output, "\n  ZMath Code  %s    |    Interactive terminal\n\n", version)
	s.say("  Type 2 + 3 and press Enter. You can also try print(\"Hi!\").")
	s.say("  :q      Simulated qubits and :q digit for the trained classifier\n  learn   Five short lessons      help   More things to try")
	s.say("  save    Keep your work          exit   Close without saving")
	s.say("")
	if learn {
		s.teach(1)
	}
	in := bufio.NewScanner(input)
	in.Buffer(make([]byte, 4096), maxSource+1)
	var block strings.Builder
	for {
		if block.Len() > 0 {
			fmt.Fprint(output, "  ...     ")
		} else {
			fmt.Fprint(output, "zmath> ")
		}
		if !in.Scan() {
			break
		}
		raw := strings.TrimRight(in.Text(), " \t\r")
		line := strings.TrimSpace(raw)
		if block.Len() > 0 {
			if line == "cancel" {
				block.Reset()
				s.say("Block cancelled.")
				continue
			}
			if line == "" || line == "end" {
				s.edit(block.String())
				block.Reset()
				continue
			}
			if block.Len()+len(raw)+5 > maxSource {
				return errors.New("block too long")
			}
			block.WriteString("\n    ")
			block.WriteString(raw)
			continue
		}
		if line == "" {
			if s.lesson > 0 {
				s.teach(s.lesson + 1)
			}
			continue
		}
		if strings.HasSuffix(line, ":") && (strings.HasPrefix(line, "for ") || strings.HasPrefix(line, "if ") || strings.HasPrefix(line, "while ")) {
			block.WriteString(line)
			s.say("Type a line for this block. Press Enter on a blank line to run it.")
			continue
		}
		if !s.line(line) {
			break
		}
	}
	if err := in.Err(); err != nil {
		return err
	}
	s.say("See you next time!")
	return nil
}
