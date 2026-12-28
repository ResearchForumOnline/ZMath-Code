//go:build !js

// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
package main

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
)

const pkgGuide = `ZMath packages | run commands in your project folder

  zmath pkg add std:stats          Install a bundled maths library offline
  zmath pkg add std:zchip_signed   Pin signed V14 conversions and mixed dot products offline
  zmath pkg add ./my_library       Pin a local library using zmath.json and lib.zm
  zmath pkg add github:OWNER/REPO@COMMIT
                                  Read a public package at a full 40-digit commit
                                  A subdirectory can follow REPO before @
  zmath pkg init NAME [1.0.0]      Create a library in the current directory
  zmath pkg list                   List names, versions and origins
  zmath pkg show NAME              Print the checked source for review
  zmath pkg verify                 Check all locked sources offline
  zmath pkg install                Restore missing standard or pinned GitHub sources
  zmath pkg update SOURCE          Explicitly replace a package of the same name
  zmath pkg remove NAME            Remove the lock entry and keep cached source

To try the bundled package put these lines in main.zm

use stats
fn main() -> i64:
    return clamp(123, 0, 100)

Run zmath run main.zm. Expect 100. Commit zmath.lock and the .zmath/packages
folder with your project. A package exports functions into one shared namespace.
No hooks run. Only an explicit package command can download a library.
`

const statsLibrary = `fn clamp(x: i64, low: i64, high: i64) -> i64:
    assert(low<=high)
    return max(low,min(high,x))

fn sum_values(a: vec) -> i64:
    let total = 0
    for i in range(len(a)):
        total += a[i]
    return total

fn mean(a: vec) -> f64:
    assert(len(a)>0)
    return f64(sum_values(a))/f64(len(a))
`

type pkgMeta struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}
type pkgRecord struct {
	pkgMeta
	Origin string `json:"origin"`
	Hash   string `json:"sha256"`
}
type pkgLock struct {
	Format   int         `json:"format"`
	Packages []pkgRecord `json:"packages"`
}

// Delay package parsing tables until a command uses a package.
// Short programs without imports only need the core VM.
func packagePattern(pattern string) func() *regexp.Regexp {
	return sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(pattern) })
}

//go:embed examples/zchip_signed/lib.zm examples/zchip_signed/zmath.json
var signedFiles embed.FS

var (
	pkgName    = packagePattern("^[a-z][a-z0-9_]{0,47}$")
	pkgVersion = packagePattern("^(0|[1-9][0-9]{0,8})[.](0|[1-9][0-9]{0,8})[.](0|[1-9][0-9]{0,8})$")
	pkgHash    = packagePattern("^[0-9a-f]{64}$")
	pinnedRepo = packagePattern("^github:([A-Za-z0-9][A-Za-z0-9-]{0,38})/([A-Za-z0-9_][A-Za-z0-9_.-]{0,99})((/[A-Za-z0-9_][A-Za-z0-9_.-]{0,63}){0,6})@([a-f0-9]{40})$")
)

func (m pkgMeta) valid() bool {
	return pkgName().MatchString(m.Name) && pkgVersion().MatchString(m.Version)
}
func hashSource(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func pkgRead(dir, path string, limit int) ([]byte, error) {
	r, e := os.OpenRoot(dir)
	if e != nil {
		return nil, e
	}
	defer r.Close()
	s, e := r.Lstat(path)
	if e != nil {
		return nil, e
	}
	if !s.Mode().IsRegular() {
		return nil, fmt.Errorf("expected a regular file at %s", path)
	}
	f, e := r.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	return readLimited(f, limit)
}
func decodePkg(b []byte, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if dec.Decode(new(any)) != io.EOF {
		return errors.New("unexpected trailing package data")
	}
	return nil
}
func readLock(dir string) (pkgLock, error) {
	var l pkgLock
	b, e := pkgRead(dir, "zmath.lock", 65536)
	if errors.Is(e, os.ErrNotExist) {
		return pkgLock{1, []pkgRecord{}}, nil
	}
	if e != nil {
		return l, e
	}
	if decodePkg(b, &l) != nil || l.Format != 1 || l.Packages == nil || len(l.Packages) > 64 {
		return l, errors.New("invalid zmath.lock")
	}
	seen := map[string]bool{}
	for _, p := range l.Packages {
		if !p.valid() || !pkgHash().MatchString(p.Hash) || seen[p.Name] ||
			(p.Origin != "local" && p.Origin != "std:stats" && p.Origin != "std:zchip_signed" && !pinnedRepo().MatchString(p.Origin)) {
			return l, errors.New("invalid or duplicate package in zmath.lock")
		}
		seen[p.Name] = true
	}
	return l, nil
}
func (l pkgLock) index(name string) int {
	for i, r := range l.Packages {
		if r.Name == name {
			return i
		}
	}
	return -1
}
func (l pkgLock) save(dir string) error {
	if len(l.Packages) > 64 {
		return errors.New("maximum 64 packages")
	}
	sort.Slice(l.Packages, func(i, j int) bool { return l.Packages[i].Name < l.Packages[j].Name })
	b, e := json.MarshalIndent(l, "", "  ")
	if e != nil {
		return e
	}
	tmp, e := os.CreateTemp(dir, ".zmath-lock-*")
	if e != nil {
		return e
	}
	defer os.Remove(tmp.Name())
	_, e = tmp.Write(append(b, '\n'))
	ce := tmp.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, "zmath.lock"))
}
func (p pkgRecord) file() string { return ".zmath/packages/" + p.Name + "-" + p.Hash + ".zm" }
func (p pkgRecord) read(dir string) ([]byte, error) {
	b, e := pkgRead(dir, p.file(), maxSource)
	if e != nil {
		return nil, e
	}
	if hashSource(b) != p.Hash {
		return nil, fmt.Errorf("package %s failed SHA-256 verification", p.Name)
	}
	return b, nil
}
func (p pkgRecord) cache(dir string, b []byte) error {
	if _, e := p.read(dir); e == nil {
		return nil
	} else if !errors.Is(e, os.ErrNotExist) {
		return e
	}
	r, e := os.OpenRoot(dir)
	if e != nil {
		return e
	}
	defer r.Close()
	for _, path := range []string{".zmath", ".zmath/packages"} {
		if e = r.Mkdir(path, 0755); e != nil && !errors.Is(e, os.ErrExist) {
			return e
		}
		info, err := r.Lstat(path)
		if err != nil || !info.IsDir() {
			return fmt.Errorf("expected a local directory at %s", path)
		}
	}
	f, e := r.OpenFile(p.file(), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if e != nil {
		return e
	}
	_, e = f.Write(b)
	closeErr := f.Close()
	if e == nil {
		e = closeErr
	}
	if e != nil {
		r.Remove(p.file())
	}
	return e
}
func checkLibrary(src string) error {
	p, e := compile(src, "zm")
	if e != nil {
		return e
	}
	if p.find("main") >= 0 {
		return errors.New("a library must only declare functions and cannot define main")
	}
	return nil
}
func getLibrary(origin string) (pkgRecord, []byte, error) {
	p := pkgRecord{Origin: origin}
	var src []byte
	if origin == "std:stats" {
		p.pkgMeta = pkgMeta{"stats", "1.0.0"}
		src = []byte(statsLibrary)
	} else {
		read := func(file string) ([]byte, error) { return pkgRead(origin, file, maxSource) }
		if origin == "std:zchip_signed" {
			read = func(file string) ([]byte, error) { return signedFiles.ReadFile("examples/zchip_signed/" + file) }
		} else if m := pinnedRepo().FindStringSubmatch(origin); m != nil {
			url := "https://raw.githubusercontent.com/" + m[1] + "/" + m[2] + "/" + m[5] + m[3] + "/"
			read = func(file string) ([]byte, error) { return fetchPackageFile(url + file) }
		} else if strings.HasPrefix(origin, "github:") || strings.HasPrefix(origin, "std:") || strings.Contains(origin, "://") {
			return p, nil, errors.New("use std:stats, std:zchip_signed, a local directory or github:OWNER/REPO@40-lowercase-hex-commit")
		} else {
			p.Origin = "local"
		}
		meta, e := read("zmath.json")
		if e != nil {
			return p, nil, e
		}
		if decodePkg(meta, &p.pkgMeta) != nil || !p.valid() {
			return p, nil, errors.New("expected a lowercase name and x.y.z version in zmath.json")
		}
		src, e = read("lib.zm")
		if e != nil {
			return p, nil, e
		}
	}
	p.Hash = hashSource(src)
	return p, src, checkLibrary(string(src))
}
func packageCLI(dir string, args []string, out io.Writer) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" {
		fmt.Fprint(out, pkgGuide)
		return nil
	}
	cmd := args[0]
	if cmd == "init" && (len(args) == 2 || len(args) == 3) {
		m := pkgMeta{args[1], "1.0.0"}
		if len(args) == 3 {
			m.Version = args[2]
		}
		if !m.valid() {
			return errors.New("use a lowercase package name and a version like 1.0.0")
		}
		meta := filepath.Join(dir, "zmath.json")
		lib := filepath.Join(dir, "lib.zm")
		b, _ := json.MarshalIndent(m, "", "  ")
		if e := writeNew(meta, append(b, '\n'), 0644); e != nil {
			return e
		}
		if _, err := os.Lstat(lib); errors.Is(err, os.ErrNotExist) {
			if e := writeNew(lib, []byte("fn "+m.Name+"_twice(n: i64) -> i64:\n    return n*2\n"), 0644); e != nil {
				return e
			}
		}
		fmt.Fprintln(out, "Created zmath.json. Edit the functions in lib.zm.")
		return nil
	}
	l, e := readLock(dir)
	if e != nil {
		return e
	}
	if len(args) == 1 && (cmd == "verify" || cmd == "list" || cmd == "install") {
		for _, p := range l.Packages {
			if cmd != "list" {
				b, err := p.read(dir)
				if errors.Is(err, os.ErrNotExist) && cmd == "install" {
					if p.Origin == "local" {
						return fmt.Errorf("restore %s from version control or add the original local library again", p.file())
					}
					r, src, err := getLibrary(p.Origin)
					if err != nil {
						return err
					}
					if r != p {
						return fmt.Errorf("restored %s differs from the lock", p.Name)
					}
					if err = p.cache(dir, src); err != nil {
						return err
					}
					b, err = p.read(dir)
					if err != nil {
						return err
					}
				} else if err != nil {
					return err
				}
				if err = checkLibrary(string(b)); err != nil {
					return err
				}
			}
			fmt.Fprintln(out, p.Name, p.Version, p.Origin)
		}
		fmt.Fprintf(out, "%d package(s)\n", len(l.Packages))
		return nil
	}
	if len(args) != 2 {
		return errors.New("try zmath pkg help")
	}
	name := args[1]
	switch cmd {
	case "show", "remove":
		i := l.index(name)
		if i < 0 {
			return errors.New("package not found")
		}
		if cmd == "show" {
			b, e := l.Packages[i].read(dir)
			if e != nil {
				return e
			}
			_, e = out.Write(b)
			return e
		}
		l.Packages = append(l.Packages[:i], l.Packages[i+1:]...)
		if e = l.save(dir); e != nil {
			return e
		}
		fmt.Fprintln(out, "Removed", name, "from zmath.lock")
	case "add", "update", "install":
		p, b, e := getLibrary(name)
		if e != nil {
			return e
		}
		i := l.index(p.Name)
		if i >= 0 {
			if cmd != "update" && p != l.Packages[i] {
				return fmt.Errorf("%s is pinned. Use zmath pkg update SOURCE to replace it", p.Name)
			}
			l.Packages[i] = p
		} else {
			if cmd == "update" {
				return errors.New("package missing. Use zmath pkg add SOURCE first")
			}
			l.Packages = append(l.Packages, p)
		}
		if e = p.cache(dir, b); e != nil {
			return e
		}
		if e = l.save(dir); e != nil {
			return e
		}
		fmt.Fprintf(out, "Installed %s %s. Put use %s at the top of your .zm file.\n", p.Name, p.Version, p.Name)
	default:
		return errors.New("try zmath pkg help")
	}
	return nil
}

// Imports are explicit and adjacent to the source. Never search parent
// directories or the network. Blank directive lines preserve line numbers.
func withPackages(dir, sourceText string) (string, error) {
	if !strings.Contains(sourceText, "use") {
		return sourceText, nil
	}
	var names []string
	// Scan only the import header, preserving all original line breaks.
	// In particular a comment or identifier containing "use" should not
	// materialize the rest of the file as a slice of strings.
	var header strings.Builder
	keep, offset, i := 0, 0, 0
	for s := range strings.SplitSeq(sourceText, "\n") {
		begin := offset
		offset += len(s) + 1
		i++
		line := strings.TrimSpace(s)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[0] != "use" || fields[1] == "=" {
			break
		}
		if len(fields) != 2 || !pkgName().MatchString(fields[1]) {
			return "", diagnostic{i, "use one package name per line"}
		}
		names = append(names, fields[1])
		header.WriteString(sourceText[keep:begin])
		keep = begin + len(s)
	}
	if len(names) == 0 {
		return sourceText, nil
	}
	if dir == "" {
		return "", errors.New("package imports need a saved .zm file")
	}
	l, e := readLock(dir)
	if e != nil {
		return "", e
	}
	buf := &header
	buf.WriteString(sourceText[keep:])
	seen := map[string]bool{}
	for _, name := range names {
		if seen[name] {
			return "", fmt.Errorf("duplicate package %s", name)
		}
		seen[name] = true
		k := l.index(name)
		if k < 0 {
			return "", fmt.Errorf("package %s is missing. Try zmath pkg help", name)
		}
		b, e := l.Packages[k].read(dir)
		if e != nil {
			return "", fmt.Errorf("package %s: %w", name, e)
		}
		if buf.Len()+len(b)+2 > maxSource {
			return "", errors.New("combined sources exceed 1 MiB")
		}
		if err := checkLibrary(string(b)); err != nil {
			return "", fmt.Errorf("package %s: %w", name, err)
		}
		buf.WriteString("\n\n")
		buf.Write(b)
	}
	return buf.String(), nil
}
