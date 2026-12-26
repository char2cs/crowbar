package tag_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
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
		Name  string
		value fieldRules
		want  string
	}{
		{Name: "empty values", value: fieldRules{}, want: `{"plain":"","Unnamed":""}`},
		{Name: "filled values", value: fieldRules{Plain: "a", Omitted: "b", Skipped: "c", Unnamed: "d", Optional: &text, hidden: "e"}, want: `{"plain":"a","omitted":"b","Unnamed":"d","optional":"x"}`},
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			requireEncoded(t, tc.value, tc.want)
		})
	}
}

func requireEncoded(
	t *testing.T,
	value any,
	want string,
) {
	t.Helper()
	got, err := codec.EncodeJSON(value)
	if err != nil || string(got) != want {
		t.Fatalf("EncodeJSON() = %s, %v; want %s", got, err, want)
	}
}
