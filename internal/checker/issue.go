package checker

import (
	"fmt"

	"logeventchecker/internal/model"
)

// ── Issue ───────────────────────────────────────────────────────────────//

// Issue describes a single problem found while checking event usages
// against their definitions. File and Line are empty/zero for issues that
// aren't tied to a specific call site (e.g. an event that is never used).
type Issue struct {
	File      string
	Line      int
	EventName string
	Message   string
}

// NewIssue returns an Issue with the given location, event name, and
// message.
func NewIssue(file string, line int, eventName string, message string) Issue {
	return Issue{
		File:      file,
		Line:      line,
		EventName: eventName,
		Message:   message}
}

// String renders an Issue as a single human-readable line, prefixed with
// its file:line location when one is available.
func (i Issue) String() string {
	if i.File == "" {
		return i.Message
	}
	return fmt.Sprintf("%s:%d: %s", i.File, i.Line, i.Message)
}

// ── Issues ──────────────────────────────────────────────────────────────//

// Issues is an ordered collection of Issue values found while checking.
type Issues []Issue

// NewIssues returns an empty Issues collection, ready to have issues
// appended via Add.
func NewIssues() Issues {
	return nil
}

// Add appends issue to is.
func (is *Issues) Add(issue Issue) {
	*is = append(*is, issue)
}

// AddUnknownEvent appends an issue for a usage that references a LogEvent
// with no matching definition.
func (is *Issues) AddUnknownEvent(u model.Usage, file string) {
	is.Add(NewIssue(file, u.Line, u.EventName,
		fmt.Sprintf("unknown LogEvent %s", u.EventName)))
}

// AddMissingFieldIssues appends an issue for every placeholder ev's message
// requires that u did not supply as a field.
func (is *Issues) AddMissingFieldIssues(u model.Usage, file string, ev model.Event) {
	have := map[string]bool{}
	for _, f := range u.FieldNames {
		have[f] = true
	}

	for _, p := range ev.Placeholders {
		if !have[p] {
			is.Add(NewIssue(file, u.Line, u.EventName,
				fmt.Sprintf("%s missing field %q", u.EventName, p)))
		}
	}
}

// AddUnexpectedFieldIssues appends an issue for every field u supplied that
// isn't one of ev's message placeholders.
func (is *Issues) AddUnexpectedFieldIssues(u model.Usage, file string, ev model.Event) {
	required := map[string]bool{}
	for _, p := range ev.Placeholders {
		required[p] = true
	}

	for _, f := range u.FieldNames {
		if !required[f] {
			is.Add(NewIssue(file, u.Line, u.EventName,
				fmt.Sprintf("%s unexpected field %q", u.EventName, f)))
		}
	}
}

// AddUnusedEventIssues appends an issue for every event defined in
// a.Events whose name does not appear in used.
func (is *Issues) AddUnusedEventIssues(a *model.Analysis, used map[string]bool) {
	for name := range a.Events {
		if !used[name] {
			is.Add(NewIssue("", 0, name,
				fmt.Sprintf("%s is defined but never used", name)))
		}
	}
}
