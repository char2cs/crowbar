package payload_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"

	modeltool "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/mapper/event/payload"
)

type memoryBlobs struct {
	failing bool
	stored  map[string][]byte
}

func (m *memoryBlobs) Put(
	data []byte,
) (
	string,
	error,
) {
	if m.failing {
		return "", errors.New("disk full")
	}
	ref := "blob-" + string(rune('a'+len(m.stored)))
	m.stored[ref] = data
	return ref, nil
}

func (m *memoryBlobs) Get(
	ref string,
) (
	[]byte,
	error,
) {
	return m.stored[ref], nil
}

func TestPayloadsPut(t *testing.T) {
	whole := strings.Repeat("é", 40_000)
	cases := []struct {
		name       string
		failing    bool
		tool       *modeltool.Event
		wantInput  string
		wantResult string
		wantStored int
	}{
		{name: "no tool stores nothing", tool: nil},
		{name: "a tool with no payloads stores nothing", tool: &modeltool.Event{}},
		{
			name:       "input and result are stored apart",
			tool:       &modeltool.Event{Input: []byte("args"), Result: []byte("out")},
			wantInput:  "args",
			wantResult: "out",
			wantStored: 2,
		},
		{
			name:       "a failed tool's whole error is its result",
			tool:       &modeltool.Event{Error: whole},
			wantResult: whole,
			wantStored: 1,
		},
		{
			name:       "a short error is no result",
			tool:       &modeltool.Event{Error: "short"},
			wantStored: 0,
		},
		{
			name:    "a store that fails leaves the refs empty",
			failing: true,
			tool:    &modeltool.Event{Input: []byte("args"), Result: []byte("out")},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			blobs := &memoryBlobs{failing: tc.failing, stored: map[string][]byte{}}

			refs := payload.NewPayloads(blobs).Put(context.Background(), tc.tool)

			require.Len(t, blobs.stored, tc.wantStored)
			assert.Equal(t, tc.wantInput, string(blobs.stored[refs.Input]))
			assert.Equal(t, tc.wantResult, string(blobs.stored[refs.Result]))
			assert.Equal(t, tc.wantStored == 0, refs == ingest.Refs{})
		})
	}
}
