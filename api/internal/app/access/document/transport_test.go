package document_test

import (
	"context"
	"net"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	access "github.com/char2cs/crowbar/api/internal/app/access/document"
)

func contextAt(
	addr net.Addr,
) context.Context {
	if addr == nil {
		return context.Background()
	}
	return context.WithValue(context.Background(), http.LocalAddrContextKey, addr)
}

func TestTransportOf(
	t *testing.T,
) {
	tests := []struct {
		name string
		addr net.Addr
		want access.Transport
	}{
		{"unix socket is local", &net.UnixAddr{Name: "/s", Net: "unix"}, access.TransportLocal},
		{"tcp is remote", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 1}, access.TransportRemote},
		{"no address is remote", nil, access.TransportRemote},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, access.TransportOf(contextAt(tt.addr)))
		})
	}
}
