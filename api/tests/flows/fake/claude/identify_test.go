package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIdentify(t *testing.T) {
	tests := []struct {
		name   string
		prefix string
	}{
		{name: "tool", prefix: "toolu_"},
		{name: "agent", prefix: "a"},
		{name: "bare", prefix: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			first, second := identify(tc.prefix), identify(tc.prefix)
			require.True(t, strings.HasPrefix(first, tc.prefix))
			require.Len(t, first, len(tc.prefix)+16)
			require.NotEqual(t, first, second)
		})
	}
}
