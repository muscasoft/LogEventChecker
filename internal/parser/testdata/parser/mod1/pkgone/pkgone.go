// Package pkgone is scanned by parser_test.go's LoadAll/caching tests. Its
// exact event/usage content doesn't matter to those tests -- what matters
// is that it produces at least one event and one usage, and that editing
// this file changes its content hash.
package pkgone

import "fakelog"

type LogEvent string

const EventOne LogEvent = "pkgone event about {thing}"

func Run() {
	fakelog.Info("msg", fakelog.LogEvent("literal"), fakelog.String("thing", "x"))
}
