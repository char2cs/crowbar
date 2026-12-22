package documentview_test

import (
	"context"
	"net"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model/documentview"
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
		want documentview.Transport
	}{
		{"unix socket is local", &net.UnixAddr{Name: "/s", Net: "unix"}, documentview.TransportLocal},
		{"tcp is remote", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 1}, documentview.TransportRemote},
		{"no address is remote", nil, documentview.TransportRemote},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, documentview.TransportOf(contextAt(tt.addr)))
		})
	}
}
