// Package fakelog stands in for the real logging package during
// usages_test.go. It mirrors just enough of the shape usages.go looks
// for: a LogEvent type, top-level entry points (Debug/Info/Warn/Error and
// their *If variants), a fluent Else(...) chain, and named field
// constructors plus an Err helper.
//
// Field-taking parameters are typed interface{} rather than a concrete
// Field type so that fixture call sites can pass arbitrary expressions
// (including calls to unrelated functions, or plain variables) in the
// trailing field position without tripping Go's type checker -- usages.go
// itself never inspects the static type of those arguments, only whether
// each one is a call to a recognized field-builder.
package fakelog

// LogEvent is the type events_test.go and usages_test.go fixtures use for
// their log message templates.
type LogEvent string

// Field is returned by this package's own field constructors. Its shape
// doesn't matter to the checker; only the constructor function identity
// does.
type Field struct {
	Name string
}

func Debug(msg string, event LogEvent, fields ...interface{}) {}
func Info(msg string, event LogEvent, fields ...interface{})  {}
func Warn(msg string, event LogEvent, fields ...interface{})  {}
func Error(msg string, event LogEvent, fields ...interface{}) {}

// Chain is returned by the *If variants and supports the fluent Else(...)
// call usages.go also recognizes.
type Chain struct{}

func DebugIf(cond bool, msg string, event LogEvent, fields ...interface{}) *Chain {
	return &Chain{}
}
func InfoIf(cond bool, msg string, event LogEvent, fields ...interface{}) *Chain {
	return &Chain{}
}
func WarnIf(cond bool, msg string, event LogEvent, fields ...interface{}) *Chain {
	return &Chain{}
}
func ErrorIf(cond bool, msg string, event LogEvent, fields ...interface{}) *Chain {
	return &Chain{}
}

// Else is the fluent chaining call usageFromElseCall matches.
func (c *Chain) Else(event LogEvent, fields ...interface{}) {}

// Named field constructors recognized by fieldNameFromCall's logpkg branch.
func String(name string, v string) Field             { return Field{Name: name} }
func Strings(name string, v []string) Field          { return Field{Name: name} }
func Int(name string, v int) Field                   { return Field{Name: name} }
func Bool(name string, v bool) Field                 { return Field{Name: name} }
func Float64(name string, v float64) Field           { return Field{Name: name} }
func Duration(name string, v int64) Field            { return Field{Name: name} }
func StringFn(name string, fn func() string) Field   { return Field{Name: name} }
func IntFn(name string, fn func() int) Field         { return Field{Name: name} }
func BoolFn(name string, fn func() bool) Field       { return Field{Name: name} }
func Float64Fn(name string, fn func() float64) Field { return Field{Name: name} }
func DurationFn(name string, fn func() int64) Field  { return Field{Name: name} }

// Err always maps to the field name "error", regardless of argument.
func Err(err error) Field { return Field{Name: "error"} }
