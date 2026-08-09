package parser

import (
	"golang.org/x/tools/go/packages"
)

// PackageData wraps a fully loaded (parsed and type-checked) package for
// use by the event and usage parsers. File hashes used to detect whether a
// package has changed live separately, in changedPackage and
// cache.PackageCache.
type PackageData struct {
	pkg *packages.Package
}

// NewPackageData returns a PackageData wrapping pkg.
func NewPackageData(pkg *packages.Package) *PackageData {
	return &PackageData{
		pkg: pkg,
	}
}
