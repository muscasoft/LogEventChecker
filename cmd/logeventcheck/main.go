// Command logeventcheck statically verifies that every LogEvent defined in
// a project's logging package is used consistently: each usage must supply
// exactly the fields the event's message placeholders require, and every
// defined event must be used at least once.
package main

import (
	"errors"
	"fmt"
	"os"

	"logeventchecker/internal/checker"
	"logeventchecker/internal/config"
	"logeventchecker/internal/logger"
	"logeventchecker/internal/parser"
)

func main() {
	cfg, err := config.Parse(os.Args[1:])
	if err != nil {
		if errors.Is(err, config.ErrHelp) {
			os.Exit(0)
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	log := logger.NewLogger(cfg.Verbose)

	analysis, err := parser.NewParser(cfg, log).LoadAll()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Fprintf(os.Stderr, "parsed %d events, %d usages, logpkg=%s\n", len(analysis.Events), len(analysis.Usages), cfg.LogPkg)

	issues, err := checker.NewChecker(analysis).Check()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, issue := range issues {
		fmt.Fprintln(os.Stderr, issue.String())
	}
	if len(issues) > 0 {
		os.Exit(1)
	}

	fmt.Println("all LogEvents are used as designed")
}
