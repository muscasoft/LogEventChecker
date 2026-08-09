// Package pkgtwo exists so parser_test.go can narrow the scan pattern to
// exclude it (e.g. "./pkgone/..." instead of "./...") and assert that its
// entry is pruned from the persisted cache.
package pkgtwo

import "fakelog"

type LogEvent string

const EventTwo LogEvent = "pkgtwo event about {thing}"

func Run() {
	fakelog.Info("msg", fakelog.LogEvent("literal"), fakelog.String("thing", "y"))
}
