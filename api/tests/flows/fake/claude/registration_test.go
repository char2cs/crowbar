package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRegistrationApplies(t *testing.T) {
	tests := []struct {
		name         string
		registration Registration
		target       string
		want         bool
	}{
		{name: "no matcher", registration: Registration{}, target: "Bash", want: true},
		{name: "exact", registration: Registration{Matcher: "TaskUpdate"}, target: "TaskUpdate", want: true},
		{name: "other tool", registration: Registration{Matcher: "TaskUpdate"}, target: "Bash", want: false},
		{name: "partial name does not match", registration: Registration{Matcher: "Task"}, target: "TaskUpdate", want: false},
		{name: "alternation", registration: Registration{Matcher: "Edit|Write"}, target: "Write", want: true},
		{name: "bad pattern", registration: Registration{Matcher: "("}, target: "Bash", want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.registration.Applies(tc.target))
		})
	}
}
