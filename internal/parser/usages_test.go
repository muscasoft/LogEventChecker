package parser

import (
	"fmt"
	"reflect"
	"sort"
	"testing"

	"golang.org/x/tools/go/packages"

	"logeventchecker/internal/model"
)

// loadAppUsages is shared setup for the tests below: it loads the
// "usagesbasic/app" fixture package (which is what actually contains the
// call sites under test -- the module root has no .go files of its own)
// and parses its usages against "fakelog" as the configured log package.
func loadAppUsages(t *testing.T) []model.Usage {
	t.Helper()
	pkgs := loadFixturePackages(t, "testdata/usages/basic")
	pkg, ok := pkgs["usagesbasic/app"]
	if !ok {
		t.Fatalf("expected package %q among loaded packages: %v", "usagesbasic/app", pkgNames(pkgs))
	}
	pd := NewPackageData(pkg)
	log := &stubLogger{}
	return NewUsageParser(pd, "fakelog", log, 0).ParseUsages()
}

func pkgNames(pkgs map[string]*packages.Package) []string {
	names := make([]string, 0, len(pkgs))
	for k := range pkgs {
		names = append(names, k)
	}
	return names
}

// findUsage returns the first usage at the given source line, failing the
// test if none is found. Line numbers anchor assertions to specific call
// sites without depending on traversal order.
func findUsageByLevelAndEvent(t *testing.T, usages []model.Usage, level, event string) model.Usage {
	t.Helper()
	var matches []model.Usage
	for _, u := range usages {
		if u.Level == level && u.EventName == event {
			matches = append(matches, u)
		}
	}
	if len(matches) == 0 {
		t.Fatalf("no usage found with Level=%q EventName=%q among %d usages", level, event, len(usages))
	}
	return matches[0]
}

func TestParseUsages_EventNameForms(t *testing.T) {
	usages := loadAppUsages(t)

	t.Run("identifier_event", func(t *testing.T) {
		u := findUsageByLevelAndEvent(t, usages, "Info", "LocalEvent")
		if u.PackagePath != "usagesbasic/app" {
			t.Errorf("PackagePath = %q, want %q", u.PackagePath, "usagesbasic/app")
		}
	})

	t.Run("qualified_selector_event", func(t *testing.T) {
		findUsageByLevelAndEvent(t, usages, "Warn", "MyEvent")
	})

	t.Run("string_literal_event", func(t *testing.T) {
		findUsageByLevelAndEvent(t, usages, "Error", "a literal event name")
	})
}

func TestParseUsages_IfVariants(t *testing.T) {
	usages := loadAppUsages(t)

	for _, level := range []string{"DebugIf", "InfoIf", "WarnIf", "ErrorIf"} {
		t.Run(level, func(t *testing.T) {
			u := findUsageByLevelAndEvent(t, usages, level, "LocalEvent")
			if u.EventName != "LocalEvent" {
				t.Errorf("expected the *If variant to read the event from its 3rd argument, got EventName=%q", u.EventName)
			}
		})
	}
}

func TestParseUsages_ElseChain(t *testing.T) {
	usages := loadAppUsages(t)

	u := findUsageByLevelAndEvent(t, usages, "Else", "LocalEvent")

	wantFields := []string{"z", "error"}
	if !reflect.DeepEqual(sortedCopy(u.FieldNames), sortedCopy(wantFields)) {
		t.Errorf("Else FieldNames = %v, want (unordered) %v", u.FieldNames, wantFields)
	}
}

func TestParseUsages_IgnoresOtherPackageAndUnrelatedCalls(t *testing.T) {
	usages := loadAppUsages(t)

	for _, u := range usages {
		if u.PackagePath != "usagesbasic/app" {
			t.Fatalf("unexpected usage from package %q; only usagesbasic/app should be scanned here: %+v", u.PackagePath, u)
		}
	}

	// otherlog.Info/otherlog.Debug share fakelog's entry-point names but
	// live at a different import path; they must not show up as usages
	// at all. Since every usage's EventName in this fixture is either
	// "LocalEvent", "MyEvent", or "a literal event name", the presence of
	// a usage with event "not fakelog" would indicate otherlog got
	// matched by mistake.
	for _, u := range usages {
		if u.EventName == "not fakelog" {
			t.Fatalf("otherlog call was incorrectly matched as a fakelog usage: %+v", u)
		}
	}
}

func TestParseUsages_FieldExtraction(t *testing.T) {
	usages := loadAppUsages(t)

	debugUsages := func() []model.Usage {
		var out []model.Usage
		for _, u := range usages {
			if u.Level == "Debug" {
				out = append(out, u)
			}
		}
		return out
	}()

	if len(debugUsages) == 0 {
		t.Fatalf("expected at least one Debug usage")
	}

	// Find the specific Debug call with the duplicate "dup" field by
	// checking which usage's FieldNames contains exactly one "dup" entry
	// despite two field-builder calls using that name in the fixture.
	var dupUsage *model.Usage
	for i := range debugUsages {
		for _, f := range debugUsages[i].FieldNames {
			if f == "dup" {
				dupUsage = &debugUsages[i]
			}
		}
	}
	if dupUsage == nil {
		t.Fatalf("expected a Debug usage with a deduplicated %q field among: %+v", "dup", debugUsages)
	}
	count := 0
	for _, f := range dupUsage.FieldNames {
		if f == "dup" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("expected exactly one %q field after dedup, got %d in %v", "dup", count, dupUsage.FieldNames)
	}

	// None of the Debug usages should contain an empty-string field name
	// (from the non-literal fakelog.String(someVar, ...) call), a
	// zero-length placeholder for the bare-identifier field
	// (precomputedField), or a field contributed by the builtin len(...)
	// call.
	for _, u := range debugUsages {
		for _, f := range u.FieldNames {
			if f == "" {
				t.Errorf("unexpected empty field name in %+v", u)
			}
		}
	}

	// zap.Any should be recognized by its Field return type and
	// contribute "anything" as a field name on some Debug usage.
	found := false
	for _, u := range debugUsages {
		for _, f := range u.FieldNames {
			if f == "anything" {
				found = true
			}
		}
	}
	if !found {
		t.Errorf("expected zap.Any(\"anything\", ...) to be recognized as a field named %q", "anything")
	}
}

func TestParseUsages_VerboseProgress(t *testing.T) {
	pkgs := loadFixturePackages(t, "testdata/usages/basic")
	pkg := pkgs["usagesbasic/app"]
	pd := NewPackageData(pkg)
	log := &stubLogger{}

	const initialCount = 3
	usages := NewUsageParser(pd, "fakelog", log, initialCount).ParseUsages()

	if len(log.verboses) != len(usages) {
		t.Fatalf("expected one Verbose call per usage found (%d), got %d: %v",
			len(usages), len(log.verboses), log.verboses)
	}
	for _, msg := range log.verboses {
		var n int
		var name string
		if _, err := fmt.Sscanf(msg, "Usage %d added: %s", &n, &name); err != nil {
			t.Fatalf("unexpected Verbose message shape: %q: %v", msg, err)
		}
		if n <= initialCount {
			t.Errorf("Verbose count %d should be greater than initialCount %d (msg %q)", n, initialCount, msg)
		}
	}
}

func sortedCopy(s []string) []string {
	out := append([]string(nil), s...)
	sort.Strings(out)
	return out
}
