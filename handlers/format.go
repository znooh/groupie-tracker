package handlers

import (
	"html/template"
	"strings"
	"unicode"
)

// templateFuncs are small helpers used by the artist details template
var templateFuncs = template.FuncMap{
	"formatLocation": formatLocation,
	"formatDate":     formatDate,
}

// formatLocation turns an API location such as "new_york-usa" into "New York, USA"
func formatLocation(raw string) string {
	city, country := raw, ""
	if i := strings.LastIndex(raw, "-"); i > 0 && i < len(raw)-1 {
		city, country = raw[:i], raw[i+1:]
	}
	city = titleWords(strings.NewReplacer("_", " ", "-", " ").Replace(city))
	if country == "" {
		return city
	}
	country = strings.ReplaceAll(country, "_", " ")
	if len(country) <= 3 { // usa, uk, uae...
		country = strings.ToUpper(country)
	} else {
		country = titleWords(country)
	}
	return city + ", " + country
}

// formatDate removes the "*" marker the API puts in front of some dates.
func formatDate(raw string) string {
	return strings.TrimPrefix(strings.TrimSpace(raw), "*")
}

// titleWords upper-cases the first letter of every word
func titleWords(s string) string {
	words := strings.Fields(s)
	for i, w := range words {
		r := []rune(w)
		r[0] = unicode.ToUpper(r[0])
		words[i] = string(r)
	}
	return strings.Join(words, " ")
}
