package refuse_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

func TestKeys(t *testing.T) {
	assert.Equal(t, "files[2].name", refuse.Indexed("files", 2, "name"))
	assert.Equal(t, "files[2]", refuse.Element("files", 2))
	assert.Equal(t, "grants.net", refuse.Member("grants", "net"))
}

func TestRejectCarriesTheKeyAndReason(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want refuse.BadPackage
	}{
		{"plain", refuse.Reject("k", "bad"), refuse.BadPackage{Key: "k", Reason: "bad"}},
		{"formatted", refuse.Rejectf("k", "bad %d", 3), refuse.BadPackage{Key: "k", Reason: "bad 3"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.err)
		})
	}
}
