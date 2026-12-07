package response_test

import (
	"bytes"
	"errors"
	"log/slog"
	"net"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
)

type closerStub struct {
	err error
}

func (c closerStub) Close() error {
	return c.err
}

func captureLogs(
	t *testing.T,
) *bytes.Buffer {
	t.Helper()
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return &logs
}

func TestCloseLogged(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantLogged bool
	}{
		{name: "clean close", err: nil, wantLogged: false},
		{name: "net closed", err: net.ErrClosed, wantLogged: false},
		{name: "os closed", err: os.ErrClosed, wantLogged: false},
		{name: "wrapped closed", err: errors.Join(errors.New("x"), net.ErrClosed), wantLogged: false},
		{name: "other failure", err: errors.New("disk"), wantLogged: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logs := captureLogs(t)

			response.CloseLogged(t.Context(), "closing thing", closerStub{err: tt.err})

			assert.Equal(t, tt.wantLogged, logs.Len() > 0)
		})
	}
}
