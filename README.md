LogEventChecker scans a Go module for LogEvent constant definitions and checks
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
