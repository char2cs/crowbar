package file

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/document"
	"github.com/char2cs/crowbar/api/internal/domain/filechange"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type recordingEmitter struct {
	signals []event.Signal
}

func (r *recordingEmitter) Signal(
	sig event.Signal,
) {
	r.signals = append(r.signals, sig)
}

func TestDispatcher_OnFileChange(t *testing.T) {
	tests := []struct {
		name   string
		evt    filechange.Event
		target string
	}{
		{name: "workspace change targets the workspace", evt: filechange.Event{WsID: "ws-1", Path: "/a"}, target: "ws-1"},
		{name: "host document targets the path", evt: filechange.Event{WsID: "ws-1", Path: "/a", Authority: document.AuthorityHost}, target: "/a"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := &recordingEmitter{}
			d := &dispatcher{emitter: rec}

			d.OnFileChange(context.Background(), tt.evt)
			d.OnFileChange(context.Background(), tt.evt)

			require.Len(t, rec.signals, 2)
			assert.Equal(t, event.FsChanged, rec.signals[0].Name)
			assert.Equal(t, tt.target, rec.signals[0].Target)
			assert.Equal(t, uint64(1), rec.signals[0].Revision)
			assert.Equal(t, uint64(2), rec.signals[1].Revision)
		})
	}
}
