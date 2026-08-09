// Package zap is a minimal stand-in for go.uber.org/zap, wired in via a
// go.mod replace directive from fixture modules that need it. It exists so
// isZapFieldConstructor's "any function returning zap.Field" detection can
// be exercised against a real, type-checked go.uber.org/zap import path
// without depending on the real module (which isn't a dependency of
// logeventchecker and may not be fetchable offline).
package zap

// Field mirrors zap.Field closely enough for identity checks: usages.go
// only cares that a function's sole return value is the Field type
// declared in this package.
type Field struct {
	Key string
}

// String and Int represent zap's many typed field constructors: usages.go
// should recognize these by return type, not by name.
func String(key string, val string) Field { return Field{Key: key} }
func Int(key string, val int) Field       { return Field{Key: key} }

// Any represents zap's catch-all constructor.
func Any(key string, val interface{}) Field { return Field{Key: key} }

// Error is named the same as fakelog's field-less Err-style special case:
// usages.go hardcodes the field name "error" for it regardless of key.
func Error(err error) Field { return Field{Key: "error"} }
