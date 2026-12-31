// Copyright (C) 2026 Toitware ApS. All rights reserved.

package main

import (
	"reflect"
	"testing"

	"github.com/toitware/can-go/pkg/dbc"
)

func TestValueNames(t *testing.T) {
	values := []dbc.ValueDescriptionDef{
		{Value: 0, Description: "Off_"},
		{Value: 1, Description: "NotUsed"},
		{Value: 2, Description: "not used"},
		{Value: 3, Description: "Not used!"},
		{Value: -3, Description: "not used"},
		{Value: 4, Description: "not used 5"},
		{Value: 5, Description: "not used"},
	}
	have := valueNames("state", values)
	want := []string{
		"STATE_OFF_",
		"STATE_NOT_USED",
		"STATE_NOT_USED_2",
		"STATE_NOT_USED_3",
		"STATE_NOT_USED_3_2",
		"STATE_NOT_USED_5",
		"STATE_NOT_USED_5_2",
	}
	if !reflect.DeepEqual(have, want) {
		t.Errorf("\nhave: %q\nwant: %q", have, want)
	}
}
