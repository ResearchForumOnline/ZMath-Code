//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const sshHelp = `Usage: zmath ssh [--user-bin] [-F trusted-ssh-config] [user@]host FILE.zm [numbers ...]

Send one ZMath source file and numeric arguments to a trusted server over
OpenSSH. Set up key access and verify the host fingerprint first. The server
must have zmath on PATH. On Linux and macOS use --user-bin for ~/.local/bin.
Only supply your own trusted SSH configuration. See docs/SSH.md.
`

// Only a simple SSH alias, hostname or address and optional username.
// Use a trusted Host alias for more complex names and custom ports.
func sshTarget(s string) bool {
	if len(s) == 0 || len(s) > 320 || strings.Count(s, "@") > 1 {
		return false
	}
	parts := strings.Split(s, "@")
	for i, p := range parts {
		if p == "" || p[0] == '-' || p[0] == '.' {
			return false
		}
		for j := 0; j < len(p); j++ {
			c := p[j]
			if !ident(c) && !digit(c) && c != '-' && c != '.' && !(i == len(parts)-1 && c == ':') {
				return false
			}
		}
	}
	return true
}

// Validate locally without executing. Preserve 64-bit integer precision,
// including on paths where Go's default JSON decoding would use float64.
func sshRequest(path string, args []string) ([]byte, error) {
	if !strings.EqualFold(filepath.Ext(path), ".zm") {
		return nil, errors.New("ssh requires a .zm source file")
	}
	src, err := source(path)
	if err != nil {
		return nil, err
	}
	p, err := compile(src, "zm")
	if err != nil {
		return nil, err
	}
	idx := p.find("main")
	if idx < 0 {
		return nil, errors.New("ssh requires a main function")
	}
	f := p.Funcs[idx]
	if f.Result == "vec" {
		return nil, errors.New("return a scalar to the caller")
	}
	types := f.Types[:f.Params]
	values, err := arguments(args, types)
	if err != nil {
		return nil, err
	}
	q := request{Action: "run", Source: src}
	for i, x := range values {
		var v string
		switch types[i] {
		case "f64":
			v = strconv.FormatFloat(math.Float64frombits(uint64(x)), 'g', -1, 64)
		case "z5":
			v = strconv.Itoa(int(decodeWord(x)))
		default:
			v = strconv.FormatInt(x, 10)
		}
		q.Args = append(q.Args, json.Number(v))
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err = enc.Encode(q); err != nil {
		return nil, err
	}
	if buf.Len() > maxRequestLine {
		return nil, errors.New("source exceeds the encoded bridge request limit")
	}
	return buf.Bytes(), nil
}

type sshTransport func(context.Context, []string, []byte) ([]byte, error)

func remoteRun(ctx context.Context, args []string, send sshTransport) (reply, error) {
	flags := flag.NewFlagSet("ssh", flag.ContinueOnError)
	flags.SetOutput(new(bytes.Buffer))
	userBin := flags.Bool("user-bin", false, "use the POSIX user installation")
	config := flags.String("F", "", "trusted SSH configuration file")
	if err := flags.Parse(args); err != nil {
		return reply{}, errors.New(sshHelp)
	}
	a := flags.Args()
	if len(a) < 2 || !sshTarget(a[0]) {
		return reply{}, errors.New(sshHelp)
	}
	data, err := sshRequest(a[1], a[2:])
	if err != nil {
		return reply{}, err
	}
	// Only the selected, fixed command crosses the SSH shell boundary.
	// Never interpolate the file name, file contents or argument values.
	cmd := "zmath bridge"
	if *userBin {
		cmd = `"$HOME/.local/bin/zmath" bridge`
	}
	opts := []string{"-T", "-a", "-x", "-o", "BatchMode=yes", "-o", "StrictHostKeyChecking=yes", "-o", "UpdateHostKeys=no",
		"-o", "ClearAllForwardings=yes", "-o", "PermitLocalCommand=no", "-o", "ControlPath=none", "-o", "ConnectTimeout=12"}
	if *config != "" {
		opts = append(opts, "-F", *config)
	}
	opts = append(opts, "--", a[0], cmd)
	response, err := send(ctx, opts, data)
	if err != nil {
		return reply{}, err
	}
	var r reply
	if strict(response, &r) != nil || (!r.OK && r.Error == "") || (r.OK && r.Error != "") || len(r.Output) > maxOutput {
		return reply{}, errors.New("expected one ZMath reply, check the remote installation and shell startup output")
	}
	switch r.Value.(type) {
	case nil, string, json.Number:
	default:
		return reply{}, errors.New("unexpected remote result type")
	}
	return r, nil
}

// Bound both pipes even when the remote program is not a compatible bridge.
type sshBuffer struct {
	buf   bytes.Buffer
	limit int
}

func (b *sshBuffer) Write(p []byte) (int, error) {
	if len(p) > b.limit-b.buf.Len() {
		return 0, errors.New("SSH response exceeds the size limit")
	}
	return b.buf.Write(p)
}
func openSSH(ctx context.Context, opts []string, data []byte) ([]byte, error) {
	c := exec.CommandContext(ctx, "ssh", opts...)
	if c.Err != nil {
		return nil, fmt.Errorf("OpenSSH client unavailable: %w", c.Err)
	}
	c.WaitDelay = 2 * time.Second
	c.Stdin = bytes.NewReader(data)
	out := sshBuffer{limit: 6*maxOutput + 65536}
	diag := sshBuffer{limit: 65536}
	c.Stdout = &out
	c.Stderr = &diag
	if err := c.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		msg := strings.TrimSpace(diag.buf.String())
		if len(msg) > 1024 {
			msg = msg[:1024]
		}
		return nil, fmt.Errorf("SSH failed (%w). Check verified host, key access and remote zmath. %q", err, msg)
	}
	return out.buf.Bytes(), nil
}
func sshCLI(args []string) error {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		fmt.Fprint(os.Stdout, sshHelp)
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	r, err := remoteRun(ctx, args, openSSH)
	if err != nil {
		return err
	}
	return printResult(r)
}
