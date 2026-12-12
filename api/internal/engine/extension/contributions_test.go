package extension_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	extensionuse "github.com/char2cs/crowbar/api/internal/app/usecase/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

var _ extensionuse.Source = (*extension.Extension)(nil)

func TestContributionsListAnEnabledExtension(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)

	snapshot := r.ext.Contributions()

	if assert.Len(t, snapshot.Entries, 1) {
		assert.Equal(t, "Demo", snapshot.Entries[0].Name)
	}
}

func TestContributionsListNothingWhenNothingIsEnabled(t *testing.T) {
	r := newRig(t)
	r.install(t)

	assert.Empty(t, r.ext.Contributions().Entries)
}
