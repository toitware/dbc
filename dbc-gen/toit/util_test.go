// Copyright (C) 2021 Toitware ApS. All rights reserved.

package toit

import "testing"

func TestToSnakeCase(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"", ""},
		{"already_snake", "already_snake"},
		{"A", "a"},
		{"AA", "aa"},
		{"AaAa", "aa_aa"},
		{"HTTPRequest", "http_request"},
		{"BatteryLifeValue", "battery_life_value"},
		{"Id0Value", "id0_value"},
		{"ID0Value", "id0_value"},
	}
	for _, test := range tests {
		have := ToSnakeCase(test.input)
		if have != test.want {
			t.Errorf("input=%q:\nhave: %q\nwant: %q", test.input, have, test.want)
		}
	}
}

func TestToIdentifierPart(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"", ""},
		{"park", "park"},
		{"_reserved_", "_reserved_"},
		{"not used (reserved)", "not_used_reserved"},
		{"n/a", "n_a"},
		{"-1", "1"},
		{"100 %", "100"},
	}
	for _, test := range tests {
		have := ToIdentifierPart(test.input)
		if have != test.want {
			t.Errorf("input=%q:\nhave: %q\nwant: %q", test.input, have, test.want)
		}
	}
}
