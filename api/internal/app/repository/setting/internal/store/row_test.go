package store

import (
	"testing"

	"github.com/stretchr/testify/assert"

	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

func TestRowRoundTrip(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value domainsetting.Value
	}{
		{"global", domainsetting.Value{Key: "git.a", Raw: "1"}},
		{"space scoped", domainsetting.Value{Key: "git.a", Space: "s1", Raw: "2"}},
		{"reset marker", domainsetting.Value{Key: "git.a", Space: "s1", Reset: true}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mapped := fromValue(tc.value)

			assert.Equal(t, "git", mapped.Prefix)
			assert.Equal(t, tc.value, mapped.toValue())
		})
	}
}

func TestRowIDDistinguishesScopes(t *testing.T) {
	t.Parallel()

	assert.NotEqual(t, rowID("git.a", ""), rowID("git.a", "s1"))
	assert.NotEqual(t, rowID("git.a", "s1"), rowID("git.b", "s1"))
}
