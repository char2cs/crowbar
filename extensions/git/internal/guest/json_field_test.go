package guest_test

import (
	"testing"
)

type fieldRules struct {
	Plain    string `json:"plain"`
	Omitted  string `json:"omitted,omitempty"`
	Skipped  string `json:"-"`
	Unnamed  string
	Optional *string `json:"optional,omitempty"`
	hidden   string
}

func TestFieldRules(t *testing.T) {
	text := "x"
	cases := []struct {
		name  string
		value fieldRules
		want  string
	}{
		{name: "empty values", value: fieldRules{}, want: `{"plain":"","Unnamed":""}`},
		{name: "filled values", value: fieldRules{Plain: "a", Omitted: "b", Skipped: "c", Unnamed: "d", Optional: &text, hidden: "e"}, want: `{"plain":"a","omitted":"b","Unnamed":"d","optional":"x"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireEncoded(t, tc.value, tc.want)
		})
	}
}
