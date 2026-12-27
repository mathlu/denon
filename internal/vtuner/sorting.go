package vtuner

import (
	"slices"
	"strings"
	"unicode"

	"denon/internal/radiobrowser"
)

// minLanguageStations hides the long tail of misspelled and joke languages in
// radio-browser's free-text field, which would bury the real ones in an
// alphabetical list.
const minLanguageStations = 5

// sortKey orders names the way people look them up: ignoring case and
// punctuation, so "Sveriges Radio - P1" sits next to "Sveriges Radio P1".
func sortKey(name string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(name), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r)
	}), " ")
}

// byName returns a sorted copy. The sort is stable: equal names keep
// radio-browser's popularity order.
func byName[T any](items []T, name func(T) string) []T {
	out := slices.Clone(items)
	slices.SortStableFunc(out, func(a, b T) int {
		return strings.Compare(sortKey(name(a)), sortKey(name(b)))
	})
	return out
}

func stationsByName(st []radiobrowser.Station) []radiobrowser.Station {
	return byName(st, func(s radiobrowser.Station) string { return s.Name })
}

func countsByName(nc []radiobrowser.NameCount) []radiobrowser.NameCount {
	return byName(nc, func(n radiobrowser.NameCount) string { return n.Name })
}

// countriesByName also drops the leading "The" ("The Netherlands"), which
// would otherwise put two dozen countries under T.
func countriesByName(nc []radiobrowser.NameCount) []radiobrowser.NameCount {
	out := slices.Clone(nc)
	for i := range out {
		out[i].Name = strings.TrimPrefix(out[i].Name, "The ")
	}
	return countsByName(out)
}
