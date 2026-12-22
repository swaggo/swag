package swag

import (
	"strings"
	"unicode"
)

// FieldsFunc split a string s by a func splitter into max n parts
func FieldsFunc(s string, f func(rune2 rune) bool, n int) []string {
	// A span is used to record a slice of s of the form s[start:end].
	// The start index is inclusive and the end index is exclusive.
	type span struct {
		start int
		end   int
	}
	spans := make([]span, 0, 32)

	// Find the field start and end indices.
	// Doing this in a separate pass (rather than slicing the string s
	// and collecting the result substrings right away) is significantly
	// more efficient, possibly due to cache effects.
	start := -1 // valid span start if >= 0
	for end, rune := range s {
		if f(rune) {
			if start >= 0 {
				spans = append(spans, span{start, end})
				// Set start to a negative value.
				// Note: using -1 here consistently and reproducibly
				// slows down this code by a several percent on amd64.
				start = ^start
			}
		} else {
			if start < 0 {
				start = end
				if n > 0 && len(spans)+1 >= n {
					break
				}
			}
		}
	}

	// Last field might end at EOF.
	if start >= 0 {
		spans = append(spans, span{start, len(s)})
	}

	// Create strings from recorded field indices.
	a := make([]string, len(spans))
	for i, span := range spans {
		a[i] = s[span.start:span.end]
	}
	return a
}

// FieldsByAnySpace split a string s by any space character into max n parts
func FieldsByAnySpace(s string, n int) []string {
	return FieldsFunc(s, unicode.IsSpace, n)
}

// AppendDescription appends a new string to the existing description, treating
// a trailing backslash as a line continuation.
func AppendDescription(current, addition string) string {
	if strings.HasSuffix(current, "\\") {
		return current[:len(current)-1] + addition
	}
	return current + "\n" + addition
}

// closingQuote returns the index of the quote that closes the text opened by the quote at s[start],
// or -1 if there is none. A quote inside the text is written as \". The text may also end in a
// backslash, as in "C:\" default("a"), so an escaped quote closes it if no proper end follows.
func closingQuote(s string, start int) int {
	first := -1
	for i := start + 1; i < len(s); i++ {
		if s[i] != '"' {
			continue
		}
		if first < 0 {
			first = i
		}
		if s[i-1] != '\\' {
			if i+1 == len(s) || s[i+1] == ' ' || s[i+1] == '\t' {
				return i
			}
			break
		}
	}
	return first
}
