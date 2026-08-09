// Package eventsbasic is a fixture for events_test.go. It declares its own
// LogEvent type (ParseEvents looks the type up in the scanned package's own
// scope, not in an imported package) and a range of constants exercising
// placeholder extraction and the cases ParseEvents should NOT pick up.
package eventsbasic

// LogEvent is the type events_test.go looks for.
type LogEvent string

const (
	// EventNoPlaceholders has no {placeholder} at all.
	EventNoPlaceholders LogEvent = "system started"

	// EventOnePlaceholder has exactly one.
	EventOnePlaceholder LogEvent = "user {user} logged in"

	// EventManyPlaceholders has several, in a specific order that tests
	// should assert Placeholders preserves.
	EventManyPlaceholders LogEvent = "{user} did {action} at {time}"

	// EventDuplicatePlaceholder repeats "{user}"; Placeholders should
	// dedupe it and keep only the first occurrence's position.
	EventDuplicatePlaceholder LogEvent = "{user} retried as {user}"

	// EventUnmatchedBrace has an opening brace with no closing one.
	// placeholders() should stop gracefully rather than panic, yielding
	// no placeholder for the dangling "{user".
	EventUnmatchedBrace LogEvent = "missing close brace: {user"

	// EventEmptyBraces has an empty {} pair, which should be ignored
	// (empty placeholder names are filtered out).
	EventEmptyBraces LogEvent = "empty placeholder: {} here"
)

// IotaFirst and IotaRepeat exercise a ValueSpec whose Values slice is
// shorter than its Names slice: in Go, a const spec with no `= expr` at
// all repeats the previous spec's expression list verbatim, but the AST
// node for IotaRepeat itself has an empty Values slice. ParseEvents' guard
// (`if i >= len(spec.Values) { continue }`) means IotaRepeat is currently
// NOT captured even though it is, semantically, also a LogEvent constant
// with value "repeated". This fixture documents that known limitation;
// the test should assert IotaRepeat is absent from the result.
const (
	IotaFirst LogEvent = "repeated"
	IotaRepeat
)

// ComputedEvent is LogEvent-typed but its value is a conversion
// expression, not a string literal (*ast.BasicLit). ParseEvents should
// skip it rather than panic.
const ComputedEvent LogEvent = LogEvent("computed" + "-value")

// OtherString has the same underlying type as LogEvent (string) but is a
// distinct named type, so its constant should NOT be picked up.
type OtherString string

const NotAnEvent OtherString = "user {ignored}"

// PlainString is a plain string constant, not LogEvent-typed at all.
const PlainString string = "user {ignored2}"
