package bootgate

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestState_Words(t *testing.T) {
	cases := []struct {
		name  string
		state State
		want  [2]string
	}{
		{name: "migrating", state: StateMigrating, want: [2]string{"Crowbar is updating your data… this page reloads by itself.", ""}},
		{name: "halted", state: StateHalted, want: [2]string{
			"Crowbar could not start.",
			"Fix the cause above and restart Crowbar. This page will reload once it is running.",
		}},
		{name: "unknown", state: State("other"), want: [2]string{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.state.words())
		})
	}
}
