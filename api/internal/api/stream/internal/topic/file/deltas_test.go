package file_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/file"
	"github.com/char2cs/crowbar/api/internal/domain/document"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

func changeFrame(
	data string,
) []topic.Delta {
	return []topic.Delta{{Frame: wire.Frame{T: wire.FrameSignal, Kind: wire.SignalFileChange, Data: json.RawMessage(data)}}}
}

func TestDeltas_AFileChangeOfItsAuthorityBecomesFileChange(t *testing.T) {
	workspace := `{"type":"renamed","authority":"workspace","path":"a","newPath":"b","wsId":"t1","revision":7}`
	host := `{"type":"modified","authority":"host","path":"/h/notes.md","wsId":"","revision":8}`
	tests := []struct {
		name      string
		authority document.Authority
		fact      event.Fact
		want      []topic.Delta
	}{
		{
			name:      "a workspace change without its revision",
			authority: document.AuthorityWorkspace,
			fact:      event.Fact{Name: event.FsChanged, Target: "t1", Payload: []byte(workspace)},
			want:      changeFrame(`{"type":"renamed","authority":"workspace","path":"a","newPath":"b","wsId":"t1"}`),
		},
		{
			name:      "a host change",
			authority: document.AuthorityHost,
			fact:      event.Fact{Name: event.FsChanged, Target: "/h/notes.md", Payload: []byte(host)},
			want:      changeFrame(`{"type":"modified","authority":"host","path":"/h/notes.md","wsId":""}`),
		},
		{name: "a host change is no workspace change", authority: document.AuthorityWorkspace, fact: event.Fact{Name: event.FsChanged, Payload: []byte(host)}},
		{name: "a workspace change is no host change", authority: document.AuthorityHost, fact: event.Fact{Name: event.FsChanged, Payload: []byte(workspace)}},
		{name: "another fact yields nothing", authority: document.AuthorityWorkspace, fact: event.Fact{Name: event.SlotChanged}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := file.NewDeltas(tt.authority).Deltas(t.Context(), subscription.Scope{Kind: subscription.Files, Key: "t1"}, tt.fact)

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestDeltas_AnUnreadablePayloadFails(t *testing.T) {
	deltas := file.NewDeltas(document.AuthorityWorkspace)

	_, err := deltas.Deltas(t.Context(), subscription.Scope{Kind: subscription.Files, Key: "t1"}, event.Fact{Name: event.FsChanged, Payload: []byte(`[`)})

	require.Error(t, err)
}
