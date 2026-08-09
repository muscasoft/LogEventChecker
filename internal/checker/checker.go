// Package checker cross-references parsed LogEvent definitions against
// their usages and reports discrepancies.
package checker

import (
	"fmt"
	"path/filepath"

	"logeventchecker/internal/model"
)

// Checker cross-references a completed scan's LogEvent definitions against
// their usages to find discrepancies. See Check.
type Checker struct {
	a *model.Analysis
}

// NewChecker returns a Checker that checks a.
func NewChecker(a *model.Analysis) *Checker {
	return &Checker{a: a}
}

// Check cross-references every logged usage in a against its LogEvent
// definition, verifying that each usage supplies exactly the fields the
// event's message placeholders require, and that every defined event is
// used at least once. It returns one Issue per problem found.
func (c *Checker) Check() ([]Issue, error) {
	base, err := getBaseDir()
	if err != nil {
		return nil, fmt.Errorf("determining base directory: %w", err)
	}

	issues := NewIssues()
	used := map[string]bool{}

	for _, u := range c.a.Usages {
		file := removeBaseDir(u.File, base)

		ev, ok := c.a.Events[u.EventName]
		if !ok {
			issues.AddUnknownEvent(u, file)
			continue
		}
		used[u.EventName] = true

		issues.AddMissingFieldIssues(u, file, ev)
		issues.AddUnexpectedFieldIssues(u, file, ev)
	}
	issues.AddUnusedEventIssues(c.a, used)

	return issues, nil
}

// getBaseDir returns the absolute path of the current working directory,
// used to shorten file paths in reported issues.
func getBaseDir() (string, error) {
	return filepath.Abs(".")
}

// removeBaseDir returns file relative to base. If file cannot be made
// relative to base, file is returned unchanged rather than failing the
// whole check over a cosmetic path issue.
func removeBaseDir(file string, base string) string {
	rel, err := filepath.Rel(base, file)
	if err != nil {
		return file
	}
	return rel
}
