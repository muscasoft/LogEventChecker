package parser

import (
	"fmt"
	"go/ast"
	"go/token"
	"strconv"
	"strings"

	"go/types"

	"logeventchecker/internal/model"
)

type eventParser struct {
	pkg          *PackageData
	log          Logger
	initialCount int
}

// NewEventParser returns an eventParser that inspects pkg for every
// constant of type LogEvent.
func NewEventParser(pkg *PackageData, log Logger, initialCount int) *eventParser {
	return &eventParser{
		pkg:          pkg,
		log:          log,
		initialCount: initialCount,
	}
}

// ParseEvents finds every constant of type LogEvent declared in pkg and
// returns them keyed by identifier name, reporting each one found via
// progress. If pkg does not itself declare a LogEvent type, it returns an
// empty map.
func (ep *eventParser) ParseEvents() map[string]model.Event {
	events := map[string]model.Event{}
	logEventType := ep.findNamedType("LogEvent")
	if logEventType == nil {
		return events
	}

	for _, f := range ep.pkg.pkg.Syntax {
		ast.Inspect(f, func(n ast.Node) bool {
			spec, ok := n.(*ast.ValueSpec)
			if !ok {
				return true
			}
			for i, name := range spec.Names {
				if i >= len(spec.Values) {
					continue
				}
				obj, ok := ep.pkg.pkg.TypesInfo.Defs[name].(*types.Const)
				if !ok || obj == nil {
					continue
				}
				if !types.Identical(obj.Type(), logEventType) {
					continue
				}
				bl, ok := spec.Values[i].(*ast.BasicLit)
				if !ok || bl.Kind != token.STRING {
					continue
				}
				v, err := strconv.Unquote(bl.Value)
				if err != nil {
					ep.log.Warn(fmt.Sprintf("LogEvent %s: string literal could not be unquoted: %v", name.Name, err))
					continue
				}
				events[name.Name] = model.Event{
					Name:         name.Name,
					Value:        v,
					Placeholders: placeholders(v),
				}
				ep.log.Verbose(fmt.Sprintf("Event %d added: %s", len(events)+ep.initialCount, name.Name))
			}
			return true
		})
	}

	return events
}

// findNamedType looks up a package-level type declared in pkg with the
// given name and returns its type, or nil if no such type is declared
// there.
func (ep *eventParser) findNamedType(typeName string) types.Type {
	if obj := ep.pkg.pkg.Types.Scope().Lookup(typeName); obj != nil {
		if tn, ok := obj.(*types.TypeName); ok {
			return tn.Type()
		}
	}
	return nil
}

// placeholders extracts the distinct {name} placeholders from a log message
// template, in first-seen order.
func placeholders(s string) []string {
	seen := map[string]bool{}
	var out []string
	for {
		start := strings.Index(s, "{")
		if start < 0 {
			break
		}
		end := strings.Index(s[start+1:], "}")
		if end < 0 {
			break
		}
		p := s[start+1 : start+1+end]
		if p != "" && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
		s = s[start+2+end:]
	}
	return out
}
