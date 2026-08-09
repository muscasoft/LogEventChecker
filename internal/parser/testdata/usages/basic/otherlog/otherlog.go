// Package otherlog declares functions named identically to fakelog's entry
// points, at a different import path. usages_test.go uses calls to these to
// confirm that usageFromCall matches by resolved package path, not by
// function name alone.
package otherlog

type LogEvent string

func Debug(msg string, event LogEvent, fields ...interface{}) {}
func Info(msg string, event LogEvent, fields ...interface{})  {}
