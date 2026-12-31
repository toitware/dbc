// Copyright (C) 2021 Toitware ApS. All rights reserved.

package toit

import (
	"regexp"
	"strings"

	"github.com/iancoleman/strcase"
)

var matchFirstCap = regexp.MustCompile("(.)([A-Z][a-z]+)")
var matchAllCap = regexp.MustCompile("([a-z0-9])([A-Z])")

func ToSnakeCase(str string) string {
	snake := matchFirstCap.ReplaceAllString(str, "${1}_${2}")
	snake = matchAllCap.ReplaceAllString(snake, "${1}_${2}")
	return strings.ToLower(snake)
}

var invalidIdentifierChars = regexp.MustCompile("[^a-zA-Z0-9_]+")

// ToIdentifierPart replaces everything that isn't allowed in an identifier with "_".
// The result may start with a digit. Doesn't change strings that are already valid.
func ToIdentifierPart(str string) string {
	if !invalidIdentifierChars.MatchString(str) {
		return str
	}
	return strings.Trim(invalidIdentifierChars.ReplaceAllString(str, "_"), "_")
}

func ToCamelCase(str string) string {
	return strcase.ToCamel(str)
}
