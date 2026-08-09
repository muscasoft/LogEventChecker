package parser

import (
	"fmt"
	"reflect"
	"testing"

	"logeventchecker/internal/model"
)

func TestParseEvents_NoLogEventType(t *testing.T) {
	pkg := loadFixturePackage(t, "testdata/events/noevents")
	pd := NewPackageData(pkg)
	log := &stubLogger{}

	events := NewEventParser(pd, log, 0).ParseEvents()

	if len(events) != 0 {
		t.Fatalf("expected no events for a package with no LogEvent type, got %v", events)
	}
}

func TestParseEvents_Basic(t *testing.T) {
	pkg := loadFixturePackage(t, "testdata/events/basic")
	pd := NewPackageData(pkg)
	log := &stubLogger{}

	events := NewEventParser(pd, log, 0).ParseEvents()

	cases := []struct {
		name             string
		wantValue        string
		wantPlaceholders []string
	}{
		{"EventNoPlaceholders", "system started", nil},
		{"EventOnePlaceholder", "user {user} logged in", []string{"user"}},
		{"EventManyPlaceholders", "{user} did {action} at {time}", []string{"user", "action", "time"}},
		{"EventDuplicatePlaceholder", "{user} retried as {user}", []string{"user"}},
		{"EventUnmatchedBrace", "missing close brace: {user", nil},
		{"EventEmptyBraces", "empty placeholder: {} here", nil},
		{"EventInSecondFile", "declared in a second file: {where}", []string{"where"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ev, ok := events[tc.name]
			if !ok {
				t.Fatalf("expected event %q to be found; got events: %v", tc.name, keysOf(events))
			}
			if ev.Name != tc.name {
				t.Errorf("Name = %q, want %q", ev.Name, tc.name)
			}
			if ev.Value != tc.wantValue {
				t.Errorf("Value = %q, want %q", ev.Value, tc.wantValue)
			}
			if !reflect.DeepEqual(ev.Placeholders, tc.wantPlaceholders) {
				t.Errorf("Placeholders = %v, want %v", ev.Placeholders, tc.wantPlaceholders)
			}
		})
	}

	notEvents := []string{
		"IotaRepeat",    // ValueSpec with no Values; documented current limitation
		"ComputedEvent", // LogEvent-typed but not a string literal
		"NotAnEvent",    // different named type, same underlying type
		"PlainString",   // not LogEvent-typed at all
	}
	for _, name := range notEvents {
		t.Run("not_captured/"+name, func(t *testing.T) {
			if ev, ok := events[name]; ok {
				t.Fatalf("expected %q not to be captured as an event, got %+v", name, ev)
			}
		})
	}

	// IotaFirst itself should still be captured normally.
	if ev, ok := events["IotaFirst"]; !ok || ev.Value != "repeated" {
		t.Errorf("expected IotaFirst to be captured with value %q, got %+v (ok=%v)", "repeated", ev, ok)
	}
}

func TestParseEvents_VerboseProgress(t *testing.T) {
	pkg := loadFixturePackage(t, "testdata/events/basic")
	pd := NewPackageData(pkg)
	log := &stubLogger{}

	const initialCount = 5
	events := NewEventParser(pd, log, initialCount).ParseEvents()

	if len(log.verboses) != len(events) {
		t.Fatalf("expected one Verbose call per event found (%d), got %d: %v",
			len(events), len(log.verboses), log.verboses)
	}
	// Every recorded message should be of the "Event N added: name" shape;
	// spot-check that the counts are offset by initialCount and strictly
	// increasing, without depending on AST traversal order.
	seenCounts := map[int]bool{}
	for _, msg := range log.verboses {
		var n int
		var name string
		if _, err := fmt.Sscanf(msg, "Event %d added: %s", &n, &name); err != nil {
			t.Fatalf("unexpected Verbose message shape: %q: %v", msg, err)
		}
		if n <= initialCount {
			t.Errorf("Verbose count %d should be greater than initialCount %d (msg %q)", n, initialCount, msg)
		}
		if seenCounts[n] {
			t.Errorf("duplicate Verbose count %d", n)
		}
		seenCounts[n] = true
	}
}

func TestPlaceholders(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"none", "no placeholders here", nil},
		{"one", "{a}", []string{"a"}},
		{"several_in_order", "{a} then {b} then {c}", []string{"a", "b", "c"}},
		{"duplicate_keeps_first_position", "{a} and {b} and {a}", []string{"a", "b"}},
		{"empty_braces_ignored", "{} and {a}", []string{"a"}},
		{"unmatched_open_stops_gracefully", "{a} then {unterminated", []string{"a"}},
		{"unmatched_close_ignored", "no open } here", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := placeholders(tc.in)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("placeholders(%q) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

// keysOf is a small assertion-failure-message helper.
func keysOf(events map[string]model.Event) []string {
	keys := make([]string, 0, len(events))
	for k := range events {
		keys = append(keys, k)
	}
	return keys
}
