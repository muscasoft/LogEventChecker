package logger

import (
	"fmt"
	"os"
)

// Logger writes progress and warning output to stderr. Warn always prints;
// Verbose only prints when the logger was constructed with verbose output
// enabled. Keeping the two separate means a warning about something the
// tool couldn't do (e.g. a file it failed to hash) is never accidentally
// hidden behind the -v flag, the way it would be if both went through the
// same gated call.
type Logger struct {
	verbose bool
}

// NewLogger returns a Logger. When verbose is false, calls to Verbose are
// no-ops; calls to Warn are unaffected either way.
func NewLogger(verbose bool) *Logger {
	return &Logger{verbose: verbose}
}

// Warn prints msg to stderr, regardless of verbose mode.
func (l *Logger) Warn(msg string) {
	fmt.Fprintln(os.Stderr, msg)
}

// Verbose prints msg to stderr only if the logger was constructed with
// verbose output enabled.
func (l *Logger) Verbose(msg string) {
	if !l.verbose {
		return
	}
	fmt.Fprintln(os.Stderr, msg)
}
