package parser

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"

	"logeventchecker/internal/model"
)

// zapFieldPkg and zapFieldTypeName identify go.uber.org/zap's Field type.
// Matching zap builders by their return type -- rather than enumerating
// zap's constructor names -- means new constructors (zap.Any, zap.Int64,
// etc.) are recognized automatically, without this checker needing to
// track zap's API surface.
const (
	zapFieldPkg      = "go.uber.org/zap"
	zapFieldTypeName = "Field"
)

// usageParser finds usages of logpkg's logging entry points within a
// single loaded package. Bundling pd and logpkg here, rather than passing
// them to every function individually, avoids threading the same two
// values through the whole usageFromCall/usageFromElseCall/
// getObjectFromCall call chain.
type usageParser struct {
	pd           *PackageData
	logpkg       string
	log          Logger
	initialCount int
}

// NewUsageParser returns a usageParser that inspects pd for calls into
// logpkg.
func NewUsageParser(pd *PackageData, logpkg string, log Logger, initialCount int) *usageParser {
	return &usageParser{
		pd:           pd,
		logpkg:       logpkg,
		log:          log,
		initialCount: initialCount,
	}
}

// ParseUsages finds every call in pkg to one of logpkg's logging entry
// points (Debug, Info, Warn, Error, their *If variants, and the Else
// chaining call) and returns the resulting usages, reporting each one found
// via progress. initialCount is the number of usages already found in
// packages processed earlier in this run, so progress reflects a running
// total across the whole scan rather than resetting per package.
func (up *usageParser) ParseUsages() []model.Usage {
	var usages []model.Usage

	for _, f := range up.pd.pkg.Syntax {
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}

			if usage, ok := up.usageFromCall(call); ok {
				usages = append(usages, usage)
				up.log.Verbose(fmt.Sprintf("Usage %d added: %s", len(usages)+up.initialCount, usage.EventName))
			}
			if usage, ok := up.usageFromElseCall(call); ok {
				usages = append(usages, usage)
				up.log.Verbose(fmt.Sprintf("Usage %d added: %s", len(usages)+up.initialCount, usage.EventName))
			}
			return true
		})
	}
	return usages
}

// usageFromCall matches a direct call to one of logpkg's Debug/Info/Warn/
// Error/*If functions and, if it matches, extracts the event and fields
// passed to it.
func (up *usageParser) usageFromCall(call *ast.CallExpr) (model.Usage, bool) {
	obj, ok := up.getObjectFromCall(call)
	if !ok {
		return model.Usage{}, false
	}

	fn, ok := obj.(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Pkg().Path() != up.logpkg {
		return model.Usage{}, false
	}

	name := fn.Name()
	if !isLoggingEntryPoint(name) {
		return model.Usage{}, false
	}

	eventArgIndex := 1
	if strings.HasSuffix(name, "If") {
		eventArgIndex = 2
	}

	if len(call.Args) <= eventArgIndex {
		return model.Usage{}, false
	}

	pos := up.pd.pkg.Fset.Position(call.Lparen)

	return model.Usage{
		File:        pos.Filename,
		Line:        pos.Line,
		Level:       name,
		EventName:   eventNameFromExpr(call.Args[eventArgIndex]),
		FieldNames:  up.fieldNames(call.Args[eventArgIndex+1:]),
		PackagePath: up.pd.pkg.PkgPath,
	}, true
}

// usageFromElseCall matches a call to the fluent .Else(...) chain used
// after a conditional logging call, and if it matches, extracts the event
// and fields passed to it.
func (up *usageParser) usageFromElseCall(call *ast.CallExpr) (model.Usage, bool) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Else" {
		return model.Usage{}, false
	}

	obj := up.pd.pkg.TypesInfo.Uses[sel.Sel]
	fn, ok := obj.(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Pkg().Path() != up.logpkg {
		return model.Usage{}, false
	}

	if len(call.Args) < 1 {
		return model.Usage{}, false
	}

	pos := up.pd.pkg.Fset.Position(call.Lparen)

	return model.Usage{
		File:        pos.Filename,
		Line:        pos.Line,
		Level:       "Else",
		EventName:   eventNameFromExpr(call.Args[0]),
		FieldNames:  up.fieldNames(call.Args[1:]),
		PackagePath: up.pd.pkg.PkgPath,
	}, true
}

// getObjectFromCall returns the types.Object being called, whether the call
// expression is a plain identifier or a selector (pkg.Func) call.
func (up *usageParser) getObjectFromCall(call *ast.CallExpr) (types.Object, bool) {
	switch f := call.Fun.(type) {
	case *ast.SelectorExpr:
		return up.pd.pkg.TypesInfo.Uses[f.Sel], true
	case *ast.Ident:
		return up.pd.pkg.TypesInfo.Uses[f], true
	default:
		return nil, false
	}
}

// isLoggingEntryPoint reports whether name is one of logpkg's recognized
// top-level logging functions.
func isLoggingEntryPoint(name string) bool {
	switch name {
	case "Debug", "Info", "Warn", "Error",
		"DebugIf", "InfoIf", "WarnIf", "ErrorIf":
		return true
	default:
		return false
	}
}

// eventNameFromExpr extracts the LogEvent identifier name from the
// expression passed as the event argument to a logging call. It handles a
// bare identifier, a qualified (pkg.Name) selector, and a string literal.
func eventNameFromExpr(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return e.Sel.Name
	case *ast.BasicLit:
		if e.Kind == token.STRING {
			if s, err := strconv.Unquote(e.Value); err == nil {
				return s
			}
		}
	}
	return ""
}

// fieldNames extracts the distinct field names passed as the trailing field
// arguments to a logging call, in first-seen order.
func (up *usageParser) fieldNames(args []ast.Expr) []string {
	seen := map[string]bool{}
	var out []string
	for _, a := range args {
		call, ok := a.(*ast.CallExpr)
		if !ok {
			continue
		}
		name := up.fieldNameFromCall(call, up.pd.pkg.TypesInfo)
		if name == "" {
			continue
		}
		if !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	return out
}

// fieldNameFromCall extracts the field name from a single field-builder
// call, returning "" if call is not a recognized field-builder. It
// recognizes two kinds of builders: logpkg's own named field constructors
// (String, Int, Err, ...), and any go.uber.org/zap function whose return
// type is zap.Field.
func (up *usageParser) fieldNameFromCall(call *ast.CallExpr, info *types.Info) string {
	var i *ast.Ident

	switch f := call.Fun.(type) {
	case *ast.SelectorExpr:
		i = f.Sel
	case *ast.Ident:
		i = f
	default:
		return ""
	}

	fn, ok := info.Uses[i].(*types.Func)
	if !ok || fn.Pkg() == nil {
		return ""
	}

	switch {
	case fn.Pkg().Path() == up.logpkg:
		switch i.Name {
		case "String", "Strings", "Int", "Bool", "Float64", "Duration",
			"StringFn", "IntFn", "BoolFn", "Float64Fn", "DurationFn":
			return firstArgStringLiteral(call)
		case "Err":
			return "error"
		default:
			return ""
		}

	case isZapFieldConstructor(fn):
		if i.Name == "Error" {
			return "error"
		}
		return firstArgStringLiteral(call)

	default:
		return ""
	}
}

// firstArgStringLiteral returns the unquoted string value of call's first
// argument, or "" if that argument isn't a string literal.
func firstArgStringLiteral(call *ast.CallExpr) string {
	if len(call.Args) == 0 {
		return ""
	}
	bl, ok := call.Args[0].(*ast.BasicLit)
	if !ok || bl.Kind != token.STRING {
		return ""
	}
	s, err := strconv.Unquote(bl.Value)
	if err != nil {
		return ""
	}
	return s
}

// isZapFieldConstructor reports whether fn's single return value is
// zap.Field.
func isZapFieldConstructor(fn *types.Func) bool {
	sig, ok := fn.Type().(*types.Signature)
	if !ok || sig.Results().Len() != 1 {
		return false
	}
	named, ok := sig.Results().At(0).Type().(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	return obj.Pkg() != nil && obj.Pkg().Path() == zapFieldPkg && obj.Name() == zapFieldTypeName
}
