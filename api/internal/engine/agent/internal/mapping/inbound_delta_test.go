package mapping_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestParse_ADeltaIsSequencedOnlyWhenTheDescriptorMapsAnIndex(t *testing.T) {
	plain := probeDescriptor(map[string]map[string]string{descriptor.HookMessageDelta: {"text": "t", "message_id": "m"}})
	indexed := probeDescriptor(map[string]map[string]string{
		descriptor.HookMessageDelta: {"text": "t", "index": "i", "final": "done"},
	})

	a, err := parse(plain, descriptor.HookMessageDelta, []byte(`{"t":"he","m":"m1"}`))
	require.NoError(t, err)
	b, err := parse(indexed, descriptor.HookMessageDelta, []byte(`{"t":"llo","i":3,"done":true}`))
	require.NoError(t, err)

	assert.False(t, a.Delta.Sequenced)
	assert.Equal(t, "m1", a.Delta.MessageID)
	assert.True(t, b.Delta.Sequenced)
	assert.Equal(t, 3, b.Delta.Index)
	assert.True(t, b.Delta.Final)
}
