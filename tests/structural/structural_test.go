// Package structural holds the guards that keep the architecture's
// invariants (ARCHITECTURE.md section 1) true. Each guard is a function over
// a source tree, run once on the real tree and once on a tree with a planted
// violation, so a guard that cannot fail is caught.
package structural

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

const module = "remarkablepro-display/"

// root is the repository root, two levels above this package.
func root(t *testing.T) string {
	t.Helper()
	abs, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return abs
}

// goFiles lists the non-generated Go files under dir, keyed by slash path
// relative to dir.
func goFiles(dir string) (map[string]string, error) {
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "testdata" || strings.HasPrefix(d.Name(), ".")) {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(p, ".go") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		out[filepath.ToSlash(rel)] = string(b)
		return nil
	})
	return out, err
}

// layerOf names the layer a file belongs to.
func layerOf(rel string) string {
	for _, l := range []string{"internal/domain", "internal/application", "internal/infrastructure", "internal/ui", "cmd"} {
		if strings.HasPrefix(rel, l+"/") {
			return l
		}
	}
	return ""
}

// allowed says which in-module layers each layer may import (I-1).
var allowed = map[string][]string{
	"internal/domain":         {},
	"internal/application":    {"internal/domain"},
	"internal/infrastructure": {"internal/domain", "internal/application", "internal/infrastructure"},
	"internal/ui":             {"internal/domain", "internal/application", "internal/ui"},
	"cmd":                     {"internal/application", "internal/infrastructure", "internal/ui"},
}

// forbiddenInDomain keeps the domain pure (I-2): no I/O, no clock, no
// concurrency, no randomness.
var forbiddenInDomain = []string{"os", "io", "net", "net/http", "log", "math/rand", "sync", "path", "path/filepath", "syscall"}

var wallClock = regexp.MustCompile(`time\.(Now|Since|Until|Sleep|After|Tick)\(`)

func checkBoundaries(dir string) []string {
	files, err := goFiles(dir)
	if err != nil {
		return []string{err.Error()}
	}
	var bad []string
	fset := token.NewFileSet()
	for rel, src := range files {
		layer := layerOf(rel)
		if layer == "" {
			continue
		}
		f, err := parser.ParseFile(fset, rel, src, parser.ImportsOnly)
		if err != nil {
			bad = append(bad, rel+": "+err.Error())
			continue
		}
		for _, imp := range f.Imports {
			path, _ := strconv.Unquote(imp.Path.Value)
			if strings.HasPrefix(path, module) && !permitted(layer, strings.TrimPrefix(path, module)) {
				bad = append(bad, rel+" imports "+path)
			}
			if layer == "internal/domain" && contains(forbiddenInDomain, path) {
				bad = append(bad, rel+" imports "+path+" into the domain")
			}
		}
		if layer == "internal/domain" && wallClock.MatchString(src) {
			bad = append(bad, rel+" reads the wall clock")
		}
	}
	return bad
}

func permitted(layer, target string) bool {
	for _, l := range allowed[layer] {
		if strings.HasPrefix(target, l) {
			return true
		}
	}
	return false
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// I-4: colours live only in the theme package.
var colourLiteral = regexp.MustCompile(`color\.(RGBA|NRGBA)\{`)

func checkColourHome(dir string) []string {
	files, err := goFiles(dir)
	if err != nil {
		return []string{err.Error()}
	}
	var bad []string
	for rel, src := range files {
		if strings.HasSuffix(rel, "_test.go") || strings.HasPrefix(rel, "internal/ui/theme/") {
			continue
		}
		if colourLiteral.MatchString(src) {
			bad = append(bad, rel+" defines a colour outside internal/ui/theme")
		}
	}
	return bad
}

// I-5: no user data. A UK postcode or an email address in any source or
// document would be someone's real data; stand-ins say "Sample Town".
var userData = []*regexp.Regexp{
	regexp.MustCompile(`\b[A-Z]{1,2}[0-9][0-9A-Z]? ?[0-9][ABD-HJLNP-UW-Z]{2}\b`),
	regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[a-z]{2,}`),
}

// standIn marks the reserved example domain (RFC 2606), which is never
// anyone's real address.
const standIn = "@example."

func checkNoUserData(dir string) []string {
	var bad []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (strings.HasPrefix(d.Name(), ".") || d.Name() == "fonts" || d.Name() == "testdata") {
			return filepath.SkipDir
		}
		ext := filepath.Ext(p)
		if d.IsDir() || (ext != ".go" && ext != ".md" && ext != ".json" && ext != ".ps1" && ext != ".svg") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for _, re := range userData {
			for _, m := range re.FindAllString(string(b), -1) {
				if strings.Contains(m, standIn) {
					continue
				}
				rel, _ := filepath.Rel(dir, p)
				bad = append(bad, filepath.ToSlash(rel)+" holds "+m)
			}
		}
		return nil
	})
	if err != nil {
		bad = append(bad, err.Error())
	}
	return bad
}

// I-8: the 400-line cap and its danger band.
const (
	maxLines   = 400
	dangerBand = maxLines / 20
)

func checkLineCounts(dir string) []string {
	files, err := goFiles(dir)
	if err != nil {
		return []string{err.Error()}
	}
	var bad []string
	for rel, src := range files {
		n := strings.Count(src, "\n")
		if n > maxLines || n > maxLines-dangerBand && n < maxLines {
			bad = append(bad, rel+" has "+strconv.Itoa(n)+" lines")
		}
	}
	return bad
}

var guards = map[string]func(string) []string{
	"boundaries":   checkBoundaries,
	"colour home":  checkColourHome,
	"no user data": checkNoUserData,
	"line counts":  checkLineCounts,
}

func TestTheTreeKeepsEveryInvariant(t *testing.T) {
	t.Parallel()
	for name, guard := range guards {
		for _, problem := range guard(root(t)) {
			t.Errorf("%s: %s", name, problem)
		}
	}
}

// plant writes one file into an otherwise empty tree.
func plant(t *testing.T, rel, content string) string {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestEveryGuardBitesOnAPlantedViolation(t *testing.T) {
	t.Parallel()
	plants := []struct {
		guard, rel, content string
	}{
		{"boundaries", "internal/domain/x.go", "package domain\nimport _ \"" + module + "internal/application\"\n"},
		{"boundaries", "internal/application/x.go", "package application\nimport _ \"" + module + "internal/infrastructure/qtfb\"\n"},
		{"boundaries", "internal/ui/x.go", "package ui\nimport _ \"" + module + "internal/infrastructure/feeds\"\n"},
		{"boundaries", "internal/domain/x.go", "package domain\nimport _ \"os\"\n"},
		{"boundaries", "internal/domain/x.go", "package domain\nimport \"time\"\nvar t = time.Now()\n"},
		{"colour home", "internal/ui/paint/x.go", "package paint\nimport \"image/color\"\nvar c = color.RGBA{1, 2, 3, 4}\n"},
		{"no user data", "README.md", "Lives at AB1 " + "2XY.\n"},
		{"no user data", "cmd/x.go", "package main\n// mail someone@" + "mailhost.net\n"},
		{"line counts", "cmd/x.go", "package main\n" + strings.Repeat("\n", maxLines)},
		{"line counts", "cmd/x.go", "package main\n" + strings.Repeat("\n", maxLines-dangerBand/2)},
	}
	for _, p := range plants {
		if got := guards[p.guard](plant(t, p.rel, p.content)); len(got) == 0 {
			t.Errorf("%s did not catch %s:\n%s", p.guard, p.rel, p.content)
		}
	}
}
