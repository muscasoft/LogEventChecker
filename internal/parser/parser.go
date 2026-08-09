// Package parser scans a Go module for LogEvent definitions and usages of a
// logging package's entry points, using an on-disk cache to skip packages
// that haven't changed since the last run.
package parser

import (
	"fmt"

	"golang.org/x/tools/go/packages"

	"logeventchecker/internal/cache"
	"logeventchecker/internal/config"
	"logeventchecker/internal/model"
)

// Logger is the logging behavior the parser package needs: unconditional
// warnings, and progress detail gated behind verbose mode. It's declared
// here, by the consumer, rather than in package logger, so parser has no
// import dependency on any particular logging implementation -- anything
// satisfying this two-method shape works, including a test stub.
type Logger interface {
	// Warn reports a problem that doesn't stop the scan (e.g. a file that
	// failed to hash), such that the affected package is treated as
	// changed rather than silently misreported. Warn messages are always
	// surfaced, regardless of verbose mode.
	Warn(msg string)
	// Verbose reports incremental progress during a scan. Verbose
	// messages are only surfaced when verbose output was requested.
	Verbose(msg string)
}

// changedPackage records a package that listing determined needs a full
// parse/type-check, along with the file hashes to store in the cache once
// it has been reprocessed.
type changedPackage struct {
	pkgPath    string
	fileHashes map[string]string
}

// Parser scans a module for LogEvent definitions and usages according to
// cfg, accumulating results and reporting progress as it goes. A Parser is
// built for a single LoadAll call; create a new one via NewParser for each
// scan.
type Parser struct {
	cfg    *config.Config
	log    Logger
	cache  *cache.Cache
	result *model.Analysis
	seen   map[string]struct{} // packages matched by this run's pattern
}

// NewParser returns a Parser configured by cfg, reporting scan progress
// and warnings via log.
func NewParser(cfg *config.Config, log Logger) *Parser {
	return &Parser{
		cfg: cfg,
		log: log,
		result: &model.Analysis{
			Events: map[string]model.Event{},
			Usages: []model.Usage{},
		},
	}
}

// LoadAll scans the packages matched by p's configured pattern for
// LogEvent definitions and usages of the configured logging package's
// entry points. When caching is enabled, the on-disk cache is used to skip
// packages whose files are unchanged since the last run, and is updated on
// the way out; the cache is discarded and rebuilt from scratch if it was
// produced with a different logpkg or an older cache schema. When caching
// is disabled, the cache file is never read or written and every package
// is fully parsed and type-checked.
//
// With caching enabled, loading happens in two passes so that a warm cache
// avoids the cost of type-checking. The first pass only lists package names
// and file lists (cheap) and hashes files to decide what changed. Only
// packages that actually changed go through a second, full parse/type-check
// pass.
//
// LoadAll returns an error if any scanned package failed to parse or
// type-check, or if the cache could not be read or written.
func (p *Parser) LoadAll() (*model.Analysis, error) {
	p.cache = cache.NewCache(p.cfg.CachePath)
	if p.cfg.UseCache {
		if err := p.cache.Load(); err != nil {
			return nil, err
		}
		if p.cache.LogPkg != p.cfg.LogPkg || p.cache.SchemaVersion != cache.CurrentSchemaVersion {
			p.cache.Packages = map[string]cache.PackageCache{}
		}
	}

	changed, err := p.listAndDiff()
	if err != nil {
		return nil, err
	}

	if len(changed) > 0 {
		if err := p.loadChanged(changed); err != nil {
			return nil, err
		}
	}

	if p.cfg.UseCache {
		p.cache.LogPkg = p.cfg.LogPkg
		p.cache.SchemaVersion = cache.CurrentSchemaVersion
		p.cache.Prune(p.seen)
		if err := p.cache.Save(); err != nil {
			return nil, err
		}
	}

	return p.result, nil
}

// listAndDiff lists the packages matched by p's configured pattern using a
// cheap mode (no parsing or type-checking), hashes each package's files,
// and reuses cached events/usages for any package whose hashes match the
// cache. It returns the packages that changed and therefore still need a
// full parse.
func (p *Parser) listAndDiff() ([]changedPackage, error) {
	pcfg := &packages.Config{
		Mode:  packages.NeedName | packages.NeedFiles,
		Tests: false,
	}
	listed, err := packages.Load(pcfg, p.cfg.Root)
	if err != nil {
		return nil, err
	}
	if n := packages.PrintErrors(listed); n > 0 {
		return nil, fmt.Errorf("%d package(s) matched by %q failed to list", n, p.cfg.Root)
	}

	p.seen = make(map[string]struct{}, len(listed))

	var changed []changedPackage

	for _, pkg := range listed {
		p.seen[pkg.PkgPath] = struct{}{}

		pkgHashes := p.hashFiles(pkg.GoFiles)

		prev, ok := p.cache.Packages[pkg.PkgPath]
		if ok && prev.SameFileHashes(pkgHashes) {
			for name, ev := range prev.Events {
				p.result.Events[name] = ev
			}
			p.log.Verbose(fmt.Sprintf("Cached events %d added from package %s", len(p.result.Events), pkg.PkgPath))
			p.result.Usages = append(p.result.Usages, prev.Usages...)
			p.log.Verbose(fmt.Sprintf("Cached usages %d added from package %s", len(p.result.Usages), pkg.PkgPath))
			continue
		}

		changed = append(changed, changedPackage{
			pkgPath:    pkg.PkgPath,
			fileHashes: pkgHashes})
	}

	return changed, nil
}

// loadChanged fully parses and type-checks the given changed packages by
// import path, then extracts their events and usages into p's result and
// cache.
func (p *Parser) loadChanged(changed []changedPackage) error {
	patterns := make([]string, len(changed))
	hashesByPath := make(map[string]map[string]string, len(changed))
	for i, ch := range changed {
		patterns[i] = ch.pkgPath
		hashesByPath[ch.pkgPath] = ch.fileHashes
	}

	pcfg := &packages.Config{
		Mode:  packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo | packages.NeedImports | packages.NeedDeps,
		Tests: false,
	}
	pkgs, err := packages.Load(pcfg, patterns...)
	if err != nil {
		return err
	}
	if n := packages.PrintErrors(pkgs); n > 0 {
		return fmt.Errorf("%d package(s) failed to parse or type-check", n)
	}

	for _, pkg := range pkgs {
		pd := NewPackageData(pkg)

		events := NewEventParser(pd, p.log, len(p.result.Events)).ParseEvents()
		usages := NewUsageParser(pd, p.cfg.LogPkg, p.log, len(p.result.Usages)).ParseUsages()

		p.cache.Packages[pkg.PkgPath] = cache.PackageCache{
			PackagePath: pkg.PkgPath,
			FileHashes:  hashesByPath[pkg.PkgPath],
			Events:      events,
			Usages:      usages,
		}

		for name, ev := range events {
			p.result.Events[name] = ev
		}
		p.result.Usages = append(p.result.Usages, usages...)
	}

	return nil
}

// hashFiles returns a hash of each file in files, keyed by file path. A
// file that fails to hash is reported via warn and omitted, which is
// enough to make the resulting map differ from any prior cache entry and
// so force that package to be treated as changed.
func (p *Parser) hashFiles(files []string) map[string]string {
	hashes := map[string]string{}
	for _, f := range files {
		h, err := cache.HashFile(f)
		if err != nil {
			p.log.Warn(fmt.Sprintf("could not hash %s: %v", f, err))
			continue
		}
		hashes[f] = h
	}
	return hashes
}
