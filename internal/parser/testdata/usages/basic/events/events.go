// Package events exists so usages_test.go can exercise the "qualified
// selector" form of an event argument, e.g. fakelog.Warn(msg, events.MyEvent, ...).
package events

import "fakelog"

// MyEvent is referenced from the app package as events.MyEvent.
const MyEvent fakelog.LogEvent = "qualified event about {thing}"
