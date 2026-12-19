package extension_test

import (
	"testing"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/extui"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

var _ extui.Presence = (*extension.Extension)(nil)

type displayCase struct {
	name    string
	off     bool
	id      domainextension.ID
	display string
	enabled bool
}

func TestDisplay(t *testing.T) {
	tests := []displayCase{
		{name: "an enabled extension", id: demoID, display: "Demo", enabled: true},
		{name: "an installed extension that is off", off: true, id: demoID, display: "Demo"},
		{name: "an unknown extension", id: "ghost"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c displayCase) check(t *testing.T) {
	r := newRig(t)
	r.install(t)
	if !c.off {
		require.NoError(t, r.ext.Enable(t.Context(), demoID))
	}

	name, enabled := r.ext.Display(c.id)

	assert.Equal(t, c.display, name)
	assert.Equal(t, c.enabled, enabled)
}
