package jsoncli

import (
	"testing"
)

func TestHandlerRejectsUnknownFieldsAndTrailingValues(t *testing.T) {
	handler := NewDefaultHandler()
	for _, input := range []string{
		`{"action":"snapshot","secret":true}`,
		`{"action":"snapshot"} {"action":"snapshot"}`,
	} {
		response := handler.Handle([]byte(input))
		if response.OK || response.Code != "invalid_input" {
			t.Fatalf("input %q returned %#v", input, response)
		}
	}
}

func TestHandlerRoundTrip(t *testing.T) {
	handler := NewDefaultHandler()
	inputs := []string{
		`{"action":"add_employee","employee":{"id":"e1","skills":["lead"],"availability":[{"start":"2031-03-03T00:00:00Z","end":"2031-03-04T00:00:00Z"}],"max_weekly_minutes":480}}`,
		`{"action":"add_shift","shift":{"id":"s1","start":"2031-03-03T08:00:00Z","end":"2031-03-03T12:00:00Z","needs":{"lead":1}}}`,
		`{"action":"generate","shift_ids":["s1"]}`,
		`{"action":"snapshot"}`,
	}
	for _, input := range inputs {
		if response := handler.Handle([]byte(input)); !response.OK {
			t.Fatalf("input %q failed: %#v", input, response)
		}
	}
}
