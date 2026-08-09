package parser

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"logeventchecker/internal/cache"
	"logeventchecker/internal/config"
)

// chdir switches the test process's working directory to dir for the
// duration of the calling test, restoring the original directory on
// cleanup. LoadAll relies on the process's current directory (its
// packages.Config never sets Dir), so every orchestration test below needs
// this rather than passing a directory explicitly. Because it mutates
// global process state, tests using it must not run in parallel with each
// other.
func chdir(t *testing.T, dir string) {
	t.Helper()
	abs, err := filepath.Abs(dir)
	if err != nil {
		t.Fatalf("filepath.Abs(%q): %v", dir, err)
	}
	orig, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd: %v", err)
	}
	if err := os.Chdir(abs); err != nil {
		t.Fatalf("os.Chdir(%q): %v", abs, err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(orig); err != nil {
			t.Fatalf("restoring cwd to %q: %v", orig, err)
		}
	})
}

// countContaining returns how many messages in msgs contain substr.
func countContaining(msgs []string, substr string) int {
	n := 0
	for _, m := range msgs {
		if strings.Contains(m, substr) {
			n++
		}
	}
	return n
}

func TestLoadAll_NoCache(t *testing.T) {
	chdir(t, "testdata/parser/mod1")
	cachePath := filepath.Join(t.TempDir(), "cache.json")

	cfg := &config.Config{
		LogPkg:    "fakelog",
		CachePath: cachePath,
		Root:      "./...",
		UseCache:  false,
	}
	log := &stubLogger{}
	result, err := NewParser(cfg, log).LoadAll()
	if err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	if len(result.Events) == 0 {
		t.Errorf("expected at least one event across pkgone/pkgtwo")
	}
	if len(result.Usages) == 0 {
		t.Errorf("expected at least one usage across pkgone/pkgtwo")
	}
	if _, err := os.Stat(cachePath); !os.IsNotExist(err) {
		t.Errorf("expected no cache file to be written when UseCache is false, stat err = %v", err)
	}
}

func TestLoadAll_ColdCacheWritesFile(t *testing.T) {
	chdir(t, "testdata/parser/mod1")
	cachePath := filepath.Join(t.TempDir(), "cache.json")

	cfg := &config.Config{
		LogPkg:    "fakelog",
		CachePath: cachePath,
		Root:      "./...",
		UseCache:  true,
	}
	log := &stubLogger{}
	if _, err := NewParser(cfg, log).LoadAll(); err != nil {
		t.Fatalf("LoadAll: %v", err)
	}

	var c cache.Cache
	b, err := os.ReadFile(cachePath)
	if err != nil {
		t.Fatalf("expected a cache file to be written, ReadFile: %v", err)
	}
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatalf("cache file is not valid JSON: %v", err)
	}
	if c.LogPkg != "fakelog" {
		t.Errorf("cached LogPkg = %q, want %q", c.LogPkg, "fakelog")
	}
	if c.SchemaVersion != cache.CurrentSchemaVersion {
		t.Errorf("cached SchemaVersion = %d, want %d", c.SchemaVersion, cache.CurrentSchemaVersion)
	}
	for _, want := range []string{"parsermod1/pkgone", "parsermod1/pkgtwo"} {
		if _, ok := c.Packages[want]; !ok {
			t.Errorf("expected cache to contain package %q, got keys: %v", want, keysOfCache(c.Packages))
		}
	}
}

func TestLoadAll_WarmCacheReusesUnchangedPackages(t *testing.T) {
	chdir(t, "testdata/parser/mod1")
	cachePath := filepath.Join(t.TempDir(), "cache.json")

	cfg := &config.Config{
		LogPkg:    "fakelog",
		CachePath: cachePath,
		Root:      "./...",
		UseCache:  true,
	}

	// First run: cold cache, everything gets fully parsed.
	if _, err := NewParser(cfg, &stubLogger{}).LoadAll(); err != nil {
		t.Fatalf("first LoadAll: %v", err)
	}

	// Second run against the same, unmodified source: both packages
	// should be served from the cache instead of re-parsed.
	log2 := &stubLogger{}
	if _, err := NewParser(cfg, log2).LoadAll(); err != nil {
		t.Fatalf("second LoadAll: %v", err)
	}

	if n := countContaining(log2.verboses, "Cached events"); n == 0 {
		t.Errorf("expected the warm-cache run to log at least one \"Cached events\" message, got: %v", log2.verboses)
	}
	if n := countContaining(log2.verboses, "Event "); n != 0 {
		t.Errorf("expected the warm-cache run not to re-run eventParser (no \"Event N added\" messages), got: %v", log2.verboses)
	}
}

func TestLoadAll_CacheInvalidatedOnFileChange(t *testing.T) {
	chdir(t, "testdata/parser/mod1")
	cachePath := filepath.Join(t.TempDir(), "cache.json")

	cfg := &config.Config{
		LogPkg:    "fakelog",
		CachePath: cachePath,
		Root:      "./...",
		UseCache:  true,
	}

	if _, err := NewParser(cfg, &stubLogger{}).LoadAll(); err != nil {
		t.Fatalf("first LoadAll: %v", err)
	}

	// Mutate pkgone's source, restoring it afterward so the checked-in
	// fixture isn't left modified.
	const pkgoneFile = "pkgone/pkgone.go"
	original, err := os.ReadFile(pkgoneFile)
	if err != nil {
		t.Fatalf("reading %s: %v", pkgoneFile, err)
	}
	t.Cleanup(func() {
		if err := os.WriteFile(pkgoneFile, original, 0o644); err != nil {
			t.Fatalf("restoring %s: %v", pkgoneFile, err)
		}
	})
	modified := append(append([]byte{}, original...), []byte("\n// touched by TestLoadAll_CacheInvalidatedOnFileChange\n")...)
	if err := os.WriteFile(pkgoneFile, modified, 0o644); err != nil {
		t.Fatalf("writing modified %s: %v", pkgoneFile, err)
	}

	log2 := &stubLogger{}
	if _, err := NewParser(cfg, log2).LoadAll(); err != nil {
		t.Fatalf("second LoadAll: %v", err)
	}

	// pkgtwo is untouched, so it should still be served from cache...
	if n := countContaining(log2.verboses, "parsermod1/pkgtwo"); n == 0 {
		t.Errorf("expected pkgtwo to still be cache-hit after only pkgone changed, got: %v", log2.verboses)
	}
	// ...but no "Cached events"/"Cached usages" message should mention
	// pkgone, since its changed hash should force a full reprocess.
	for _, msg := range log2.verboses {
		if strings.Contains(msg, "Cached") && strings.Contains(msg, "parsermod1/pkgone") {
			t.Errorf("expected pkgone to be reprocessed (not cache-hit) after its file changed, got: %q", msg)
		}
	}
}

func TestLoadAll_CacheDiscardedOnLogPkgMismatch(t *testing.T) {
	chdir(t, "testdata/parser/mod1")
	cachePath := filepath.Join(t.TempDir(), "cache.json")

	cfg1 := &config.Config{
		LogPkg:    "fakelog",
		CachePath: cachePath,
		Root:      "./...",
		UseCache:  true,
	}
	if _, err := NewParser(cfg1, &stubLogger{}).LoadAll(); err != nil {
		t.Fatalf("first LoadAll: %v", err)
	}

	cfg2 := &config.Config{
		LogPkg:    "some/other/logpkg",
		CachePath: cachePath,
		Root:      "./...",
		UseCache:  true,
	}
	log2 := &stubLogger{}
	if _, err := NewParser(cfg2, log2).LoadAll(); err != nil {
		t.Fatalf("second LoadAll: %v", err)
	}

	if n := countContaining(log2.verboses, "Cached events"); n != 0 {
		t.Errorf("expected a LogPkg change to discard the cache entirely (no \"Cached events\" messages), got: %v", log2.verboses)
	}
}

func TestLoadAll_CacheDiscardedOnSchemaVersionMismatch(t *testing.T) {
	chdir(t, "testdata/parser/mod1")
	cachePath := filepath.Join(t.TempDir(), "cache.json")

	// Hand-write a cache file claiming an older schema version, with a
	// plausible-looking (but effectively fake) entry for pkgone.
	stale := cache.Cache{
		LogPkg:        "fakelog",
		SchemaVersion: cache.CurrentSchemaVersion - 1,
		Packages: map[string]cache.PackageCache{
			"parsermod1/pkgone": {
				PackagePath: "parsermod1/pkgone",
				FileHashes:  map[string]string{"pkgone/pkgone.go": "deadbeef"},
			},
		},
	}
	b, err := json.Marshal(stale)
	if err != nil {
		t.Fatalf("marshal stale cache: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(cachePath), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(cachePath, b, 0o644); err != nil {
		t.Fatalf("writing stale cache: %v", err)
	}

	cfg := &config.Config{
		LogPkg:    "fakelog",
		CachePath: cachePath,
		Root:      "./...",
		UseCache:  true,
	}
	log := &stubLogger{}
	if _, err := NewParser(cfg, log).LoadAll(); err != nil {
		t.Fatalf("LoadAll: %v", err)
	}

	if n := countContaining(log.verboses, "Cached events"); n != 0 {
		t.Errorf("expected a schema version mismatch to discard the cache entirely, got: %v", log.verboses)
	}
}

func TestLoadAll_PrunesPackagesNoLongerMatched(t *testing.T) {
	chdir(t, "testdata/parser/mod1")
	cachePath := filepath.Join(t.TempDir(), "cache.json")

	cfgAll := &config.Config{
		LogPkg:    "fakelog",
		CachePath: cachePath,
		Root:      "./...",
		UseCache:  true,
	}
	if _, err := NewParser(cfgAll, &stubLogger{}).LoadAll(); err != nil {
		t.Fatalf("first LoadAll (./...): %v", err)
	}

	cfgOnlyOne := &config.Config{
		LogPkg:    "fakelog",
		CachePath: cachePath,
		Root:      "./pkgone/...",
		UseCache:  true,
	}
	if _, err := NewParser(cfgOnlyOne, &stubLogger{}).LoadAll(); err != nil {
		t.Fatalf("second LoadAll (./pkgone/...): %v", err)
	}

	c := cache.NewCache(cachePath)
	if err := c.Load(); err != nil {
		t.Fatalf("reloading cache: %v", err)
	}
	if _, ok := c.Packages["parsermod1/pkgone"]; !ok {
		t.Errorf("expected parsermod1/pkgone to remain in the cache")
	}
	if _, ok := c.Packages["parsermod1/pkgtwo"]; ok {
		t.Errorf("expected parsermod1/pkgtwo to be pruned after a run that no longer matched it")
	}
}

func TestLoadAll_ErrorOnBrokenPackageDoesNotWriteCache(t *testing.T) {
	chdir(t, "testdata/parser/broken")
	cachePath := filepath.Join(t.TempDir(), "cache.json")

	cfg := &config.Config{
		LogPkg:    "fakelog",
		CachePath: cachePath,
		Root:      "./...",
		UseCache:  true,
	}
	log := &stubLogger{}
	_, err := NewParser(cfg, log).LoadAll()
	if err == nil {
		t.Fatal("expected LoadAll to return an error for a package that fails to parse")
	}
	if _, statErr := os.Stat(cachePath); !os.IsNotExist(statErr) {
		t.Errorf("expected no cache file to be written after a failed scan, stat err = %v", statErr)
	}
}

func TestHashFiles_UnhashableFileIsWarnedAboutAndOmitted(t *testing.T) {
	dir := t.TempDir()
	goodFile := filepath.Join(dir, "good.go")
	if err := os.WriteFile(goodFile, []byte("package x\n"), 0o644); err != nil {
		t.Fatalf("writing fixture file: %v", err)
	}
	missingFile := filepath.Join(dir, "does-not-exist.go")

	log := &stubLogger{}
	p := &Parser{log: log}

	hashes := p.hashFiles([]string{goodFile, missingFile})

	if _, ok := hashes[goodFile]; !ok {
		t.Errorf("expected %s to be hashed successfully", goodFile)
	}
	if _, ok := hashes[missingFile]; ok {
		t.Errorf("expected %s to be omitted from the result", missingFile)
	}
	if len(log.warnings) != 1 {
		t.Fatalf("expected exactly one warning, got %d: %v", len(log.warnings), log.warnings)
	}
	if !strings.Contains(log.warnings[0], missingFile) {
		t.Errorf("expected the warning to mention %s, got %q", missingFile, log.warnings[0])
	}
}

func keysOfCache(m map[string]cache.PackageCache) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
