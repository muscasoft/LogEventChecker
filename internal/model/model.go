// Package model defines the data shared between the parser, cache, and
// checker packages: parsed LogEvent definitions, their usages, and the
// combined analysis result.
package model

// Analysis is the combined result of scanning a module: every LogEvent
// definition found, and every usage of a logging entry point.
type Analysis struct {
	Events map[string]Event `json:"events"`
	Usages []Usage          `json:"usages"`
}

// Event is a single LogEvent constant declaration: its identifier name, its
// string value (the log message template), and the placeholder names
// extracted from that template.
type Event struct {
	Name         string   `json:"name"`
	Value        string   `json:"value"`
	Placeholders []string `json:"placeholders"`
}

// Usage is a single call to a logging entry point (Debug, Info, Warn,
// Error, their *If variants, or Else), identifying which event it logged,
// which fields it passed, and where in the source it occurred.
type Usage struct {
	File        string   `json:"file"`
	Line        int      `json:"line"`
	Level       string   `json:"level"`
	EventName   string   `json:"event_name"`
	FieldNames  []string `json:"field_names"`
	PackagePath string   `json:"package_path"`
}
