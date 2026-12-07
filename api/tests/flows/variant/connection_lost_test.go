package variant_test

import (
	"fmt"
	"io"
	"net"
	"syscall"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"
)

func TestKill9ToleratesOnlyAConnectionLostWhenFailure(t *testing.T) {
	tests := []struct {
		name    string
		failure error
		wantErr error
	}{
		{name: "unexpected EOF", failure: fmt.Errorf("do POST /send: %w", io.ErrUnexpectedEOF)},
		{name: "reset by peer", failure: fmt.Errorf("do POST /send: %w", syscall.ECONNRESET)},
		{name: "network error", failure: &net.OpError{Op: "read", Err: syscall.ECONNREFUSED}},
		{name: "closed stream", failure: fmt.Errorf("read: %w", &websocket.CloseError{Code: websocket.CloseAbnormalClosure})},
		{name: "assertion failure", failure: errBoom, wantErr: errBoom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.failOn["do:/send"] = tc.failure
			require.ErrorIs(t, runKill9(r), tc.wantErr)
		})
	}
}
