package terminal_test

import (
	"context"
	"testing"
	"time"

	wire "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/wire"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	accessterminal "github.com/char2cs/crowbar/api/internal/app/access/terminal"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

type fakeStream struct {
	known    map[string]bool
	attached []string
	err      error
}

func (s *fakeStream) SessionExists(
	_ context.Context,
	sessionID string,
) bool {
	return s.known[sessionID]
}

func (s *fakeStream) Attach(
	_ context.Context,
	sessionID string,
	_ wire.Reader,
	_ wire.Writer,
) error {
	s.attached = append(s.attached, sessionID)
	return s.err
}

type silentWriter struct{}

func (silentWriter) WriteMessage(
	_ int,
	_ []byte,
) error {
	return nil
}

func (silentWriter) SetWriteDeadline(
	_ time.Time,
) error {
	return nil
}

func (silentWriter) Close() error {
	return nil
}

type silentReader struct{}

func (silentReader) ReadMessage() (
	messageType int,
	payload []byte,
	err error,
) {
	return 0, nil, nil
}

func TestAttachment_Exists(t *testing.T) {
	tests := []struct {
		name      string
		sessionID string
		want      bool
	}{
		{name: "known session", sessionID: "session-1", want: true},
		{name: "unknown session", sessionID: "missing"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attachment := accessterminal.NewAttachment(&fakeStream{known: map[string]bool{"session-1": true}})

			assert.Equal(t, tt.want, attachment.Exists(context.Background(), tt.sessionID))
		})
	}
}

func TestAttachment_Attach(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		wantErr error
	}{
		{name: "attaches the session"},
		{name: "engine refusal is returned", err: workbench.ErrSessionNotFound, wantErr: workbench.ErrSessionNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stream := &fakeStream{err: tt.err}

			err := accessterminal.NewAttachment(stream).Attach(
				context.Background(), "session-1", silentReader{}, silentWriter{},
			)

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, []string{"session-1"}, stream.attached)
		})
	}
}
