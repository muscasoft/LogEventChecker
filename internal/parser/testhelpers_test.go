package parser

import (
	"os"
	"sync"
	"testing"

	"golang.org/x/tools/go/packages"
)

// stubLogger records every Warn/Verbose call it receives, in order, so
// tests can assert on progress and warning output without touching
// stderr. It's safe for concurrent use, though the parser package itself
// doesn't call Logger concurrently today.
type stubLogger struct {
	mu       sync.Mutex
	warnings []string
	verboses []string
}

func (l *stubLogger) Warn(msg string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.warnings = append(l.warnings, msg)
}

func (l *stubLogger) Verbose(msg string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.verboses = append(l.verboses, msg)
}

// fullLoadMode is the packages.Load mode parser.go uses for a full
// parse/type-check pass (loadChanged). Fixture loads in events_test.go and
// usages_test.go use the same mode, since both eventParser and usageParser
// require type information.
const fullLoadMode = packages.NeedName | packages.NeedFiles | packages.NeedSyntax |
	packages.NeedTypes | packages.NeedTypesInfo | packages.NeedImports | packages.NeedDeps

// loadFixturePackage loads the single Go package rooted at dir (which must
// contain its own go.mod) with the same packages.Load mode the real parser
// uses for a full parse. It fails the test immediately if loading or
// type-checking produced any errors, so individual test cases can assume a
// clean *packages.Package.
func loadFixturePackage(t *testing.T, dir string) *packages.Package {
	t.Helper()

	cfg := &packages.Config{
		Mode:  fullLoadMode,
		Dir:   dir,
		Env:   append(os.Environ(), "GOFLAGS=-mod=mod", "GO111MODULE=on"),
		Tests: false,
	}
	pkgs, err := packages.Load(cfg, "./...")
	if err != nil {
		t.Fatalf("packages.Load(%q): %v", dir, err)
	}
	if n := packages.PrintErrors(pkgs); n > 0 {
		t.Fatalf("packages.Load(%q): %d package(s) failed to load", dir, n)
	}
	if len(pkgs) != 1 {
		t.Fatalf("packages.Load(%q): expected exactly 1 package, got %d", dir, len(pkgs))
	}
	return pkgs[0]
}

// loadFixturePackages loads every package under dir (which must contain
// its own go.mod), keyed by import path, using the same mode as
// loadFixturePackage.
func loadFixturePackages(t *testing.T, dir string) map[string]*packages.Package {
	t.Helper()

	cfg := &packages.Config{
		Mode:  fullLoadMode,
		Dir:   dir,
		Env:   append(os.Environ(), "GOFLAGS=-mod=mod", "GO111MODULE=on"),
		Tests: false,
	}
	pkgs, err := packages.Load(cfg, "./...")
	if err != nil {
		t.Fatalf("packages.Load(%q): %v", dir, err)
	}
	if n := packages.PrintErrors(pkgs); n > 0 {
		t.Fatalf("packages.Load(%q): %d package(s) failed to load", dir, n)
	}
	byPath := make(map[string]*packages.Package, len(pkgs))
	for _, p := range pkgs {
		byPath[p.PkgPath] = p
	}
	return byPath
}
