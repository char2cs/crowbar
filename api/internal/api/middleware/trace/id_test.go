package trace_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMiddleware_ReplacesMissingOrMalformed(t *testing.T) {
	tests := []struct {
		name   string
		header string
	}{
		{"missing", ""},
		{"space", "a b"},
		{"semicolon", "a;b"},
		{"non-ascii", "idé"},
		{"too long", strings.Repeat("a", 65)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			inContext, echoed := serve(t, tc.header)
			assert.NotEmpty(t, inContext)
			assert.NotEqual(t, tc.header, inContext)
			assert.Equal(t, inContext, echoed)
		})
	}
}

func TestMiddleware_MintsDistinctIDs(t *testing.T) {
	first, _ := serve(t, "")
	second, _ := serve(t, "")
	assert.NotEqual(t, first, second)
}
