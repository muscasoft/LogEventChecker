// Package app is the fixture usages_test.go loads and inspects. It calls
// fakelog's entry points in every shape usageFromCall/usageFromElseCall are
// meant to recognize, plus a few shapes they should NOT match, so a single
// ParseUsages() call can be asserted against exhaustively.
package app

import (
	"fmt"

	"fakelog"
	"go.uber.org/zap"

	"usagesbasic/events"
	"usagesbasic/otherlog"
)

// LocalEvent is referenced as a bare identifier in calls below.
const LocalEvent fakelog.LogEvent = "local event about {x}"

func Run(err error, someVar string) {
	// --- EventName extraction: identifier, qualified selector, string literal ---
	fakelog.Info("msg", LocalEvent, fakelog.String("x", "1"))
	fakelog.Warn("msg", events.MyEvent, fakelog.Int("count", 2))
	fakelog.Error("literal event message", "a literal event name", fakelog.Err(err))

	// --- *If variants: event is the 3rd argument, not the 2nd ---
	fakelog.DebugIf(true, "msg", LocalEvent, fakelog.Bool("ok", true))
	fakelog.InfoIf(false, "msg", LocalEvent)
	fakelog.WarnIf(true, "msg", LocalEvent)
	fakelog.ErrorIf(true, "msg", LocalEvent, fakelog.Err(err))

	// --- Fluent Else(...) chain, including zap field builders ---
	fakelog.InfoIf(false, "msg", LocalEvent).Else(LocalEvent, zap.String("z", "v"), zap.Error(err))

	// --- Field extraction edge cases ---
	// Duplicate field names, first-seen order preserved.
	fakelog.Debug("msg", LocalEvent, fakelog.String("dup", "a"), fakelog.String("dup", "b"))
	// First argument not a string literal: field name resolves to "" and
	// is dropped, not included as an empty string.
	fakelog.Debug("msg", LocalEvent, fakelog.String(someVar, "v"))
	// A non-call trailing argument (bare identifier) is ignored, not an
	// error.
	fakelog.Debug("msg", LocalEvent, precomputedField)
	// A call to a function that is neither a fakelog field builder nor a
	// zap field constructor (here, the builtin len) contributes no field
	// name.
	fakelog.Debug("msg", LocalEvent, len("x"))
	// zap's catch-all constructor, recognized purely by its Field return
	// type rather than by an enumerated name.
	fakelog.Debug("msg", LocalEvent, zap.Any("anything", 42))

	// --- Should NOT be matched at all ---
	// Same function names, different package: must not be attributed to
	// fakelog's usages.
	otherlog.Info("msg", "not fakelog")
	otherlog.Debug("msg", "not fakelog")
	// An unrelated call entirely.
	fmt.Println("just logging to stdout, not a usage")
}

var precomputedField fakelog.Field
