// Package config parses logeventcheck's command-line flags into a single
// Config value that can be passed explicitly to the functions that need it.
package config

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

const (
	defaultRoot  = "./..."
	defaultCache = ".cache/logeventchecker.json"
)

// ErrHelp is returned by Parse when help was requested (-help/-h), so the
// caller can tell "help was requested" apart from a real flag error and
// exit 0 with the usage text already printed, instead of exiting non-zero.
var ErrHelp = flag.ErrHelp

// Config holds logeventcheck's resolved command-line configuration.
type Config struct {
	// LogPkg is the import path of the logging package whose LogEvent
	// type, constants, and entry-point functions are being checked.
	LogPkg string
	// CachePath is where the on-disk scan cache is read from and written
	// to. Ignored when UseCache is false.
	CachePath string
	// Root is the package pattern passed to the Go loader (e.g. "./...").
	Root string
	// UseCache reports whether the on-disk cache should be used.
	UseCache bool
	// Verbose enables progress output while scanning.
	Verbose bool
}

// Parse parses args (typically os.Args[1:]) into a Config. It uses its own
// flag.FlagSet rather than the global flag.CommandLine, so it can be called
// safely from tests without interfering with other flag parsing.
//
// Parse returns ErrHelp if -help/-h was given (usage text has already been
// printed by the time it returns). It returns a different error if the
// flags are malformed or if -logpkg was not provided.
func Parse(args []string) (*Config, error) {
	fs := flag.NewFlagSet("logeventcheck", flag.ContinueOnError)

	var logpkg string
	fs.StringVar(&logpkg, "logpkg", "", "import path of the logging package to check against (required)")
	fs.StringVar(&logpkg, "l", "", "shorthand for -logpkg")

	var root string
	fs.StringVar(&root, "root", defaultRoot, "package pattern to analyze")
	fs.StringVar(&root, "r", defaultRoot, "shorthand for -root")

	var cachePath string
	fs.StringVar(&cachePath, "cache", defaultCache, "cache file path")
	fs.StringVar(&cachePath, "c", defaultCache, "shorthand for -cache")

	var nocache bool
	fs.BoolVar(&nocache, "nocache", false, "disable the on-disk cache and always do a full scan")
	fs.BoolVar(&nocache, "nc", false, "shorthand for -nocache")

	var verbose bool
	fs.BoolVar(&verbose, "verbose", false, "verbose output")
	fs.BoolVar(&verbose, "v", false, "shorthand for -verbose")

	var help bool
	fs.BoolVar(&help, "help", false, "show this help message")
	fs.BoolVar(&help, "h", false, "shorthand for -help")

	fs.Usage = func() { printUsage(fs.Output()) }

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil, ErrHelp
		}
		return nil, err
	}

	if help {
		printUsage(os.Stdout)
		return nil, ErrHelp
	}

	normalizedLogpkg := strings.ReplaceAll(logpkg, `\`, "/")
	if normalizedLogpkg == "" {
		return nil, fmt.Errorf("-logpkg is required")
	}

	return &Config{
		LogPkg:    normalizedLogpkg,
		CachePath: cachePath,
		Root:      root,
		UseCache:  !nocache,
		Verbose:   verbose,
	}, nil
}

// printUsage writes logeventcheck's help text to fs's configured output
// (stderr by default).
func printUsage(w io.Writer) {
	fmt.Fprint(w, `logeventcheck scans a Go module for LogEvent constant definitions and checks
their usage against a configured logging package: every event's message
placeholders must match the fields passed at call sites, and every defined
event must be used at least once.

Usage:
  logeventcheck -logpkg <import path> [flags]

Required:
  -logpkg, -l string
        Import path of the logging package whose LogEvent type, constants,
        and entry-point functions (Debug, Info, Warn, Error, and their *If/
        Else variants) are being checked.

Optional:
  -root, -r string
        Package pattern to analyze, in the same form accepted by "go build".
        (default "./...")

  -cache, -c string
        Path to the on-disk scan cache.
        (default ".cache/logeventchecker.json")

  -nocache, -nc
        Disable the on-disk cache and always do a full scan.
        (default false)

  -verbose, -v
        Print progress while scanning to stderr. Warnings are always
        printed regardless of this flag.
        (default false)

  -help, -h
        Show this help message.

Examples:
  logeventcheck -logpkg github.com/you/yourapp/internal/logging
  logeventcheck -l github.com/you/yourapp/internal/logging -r ./cmd/... -nc
  logeventcheck -l github.com/you/yourapp/internal/logging -c /tmp/lec-cache.json -v

Exit status:
  0  no issues found, or -help was given
  1  issues found, or the scan itself failed
  2  invalid flags (e.g. -logpkg not provided)
`)
}
