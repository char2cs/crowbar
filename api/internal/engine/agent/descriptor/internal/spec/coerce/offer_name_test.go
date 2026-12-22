package coerce_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/coerce"
)

func TestOfferName(t *testing.T) {
	testCases := []struct {
		name  string
		offer any
		want  string
	}{
		{"string", "allow", "allow"},
		{"single key mapping", map[string]any{"allow_always": nil}, "allow_always"},
		{"multi key mapping", map[string]any{"a": 1, "b": 2}, ""},
		{"empty mapping", map[string]any{}, ""},
		{"other type", 7, ""},
		{"nil", nil, ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.want, coerce.OfferName(testCase.offer))
		})
	}
}
