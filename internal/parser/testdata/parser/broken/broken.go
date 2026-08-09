// Package broken deliberately fails to parse, so parser_test.go can assert
// that LoadAll returns a non-nil error (and does not write a cache file)
// when a matched package fails to list/parse.
package broken

func Run( {
