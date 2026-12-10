package offer_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/offer"
)

func TestInterop(t *testing.T) {
	got, ask := read(t,
		edit{old: "provides: []", replacement: "provides: [crowbar:forge/hosting@1.0.0]"},
		edit{old: "uses: []", replacement: "uses: [{ iface: crowbar:review/threads@2.1.0 }]"},
	)

	assert.Equal(t, []offer.Interface{{Ref: "crowbar:forge/hosting@1.0.0"}}, got.Provides)
	assert.Equal(t, []string{"crowbar:review/threads@2.1.0"}, got.Uses)
	assert.Contains(t, ask.Capabilities, grant.Use("crowbar:review/threads"))
}
