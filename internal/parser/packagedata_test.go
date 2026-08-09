package parser

import "testing"

// PackageData is a thin wrapper; its real exercise happens incidentally
// via events_test.go and usages_test.go, which both depend on it exposing
// the underlying *packages.Package correctly. This test just confirms the
// wrapper stores what it's given and doesn't nil out or copy oddly.
func TestNewPackageData(t *testing.T) {
	pkg := loadFixturePackage(t, "testdata/events/basic")

	pd := NewPackageData(pkg)
	if pd == nil {
		t.Fatal("NewPackageData returned nil")
	}
	if pd.pkg != pkg {
		t.Fatalf("PackageData.pkg = %p, want the exact package passed in (%p)", pd.pkg, pkg)
	}
	if pd.pkg.PkgPath != "eventsbasic" {
		t.Errorf("PkgPath = %q, want %q", pd.pkg.PkgPath, "eventsbasic")
	}
}
