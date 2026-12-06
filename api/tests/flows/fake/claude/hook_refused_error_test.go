package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHookRefusedError(t *testing.T) {
	tests := []struct {
		name string
		err  HookRefusedError
		want string
	}{
		{name: "forbidden", err: HookRefusedError{Route: "tool_pre", Status: 403, Body: "no"}, want: "hook tool_pre refused with 403: no"},
		{name: "empty body", err: HookRefusedError{Route: "turn_stop", Status: 500}, want: "hook turn_stop refused with 500: "},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.err.Error())
			require.ErrorIs(t, tc.err, ErrHookRefused)
		})
	}
}
