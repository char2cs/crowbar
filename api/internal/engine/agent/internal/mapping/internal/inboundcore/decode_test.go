package inboundcore_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcore"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestParse_AnEmptyPayloadIsNotAnError(t *testing.T) {
	d := probeDescriptor(map[string]map[string]string{descriptor.HookTurnStop: {"message": "last"}})

	ev, err := parse(d, descriptor.HookTurnStop, nil)

	require.NoError(t, err)
	assert.Empty(t, ev.Message)
}

func TestParse_MalformedPayloadIsAnError(t *testing.T) {
	d := probeDescriptor(map[string]map[string]string{descriptor.HookTurnStop: {"message": "last"}})

	_, err := parse(d, descriptor.HookTurnStop, []byte(`{not json`))

	assert.Error(t, err)
}

func TestParse_UnsupportedFormatIsAnError(t *testing.T) {
	d := probeDescriptor(map[string]map[string]string{descriptor.HookTurnStop: {"message": "last"}})
	d.Runtime.Hooks.Format = "toml"

	_, err := parse(d, descriptor.HookTurnStop, []byte(`{}`))

	assert.ErrorIs(t, err, inboundcore.ErrUnsupportedFormat)
}
