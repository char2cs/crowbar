package document_test

import (
	"context"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream"
	access "github.com/char2cs/crowbar/api/internal/app/access/document"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var _ stream.SourceDocAdmitter = (*access.Service)(nil)

func TestService_Admit(
	t *testing.T,
) {
	r := newRig(t, ownedPlace(), nil)
	target := filepath.Join(r.dir, "real")
	require.NoError(t, os.Mkdir(target, dirMode))
	canon, err := filepath.EvalSymlinks(target)
	require.NoError(t, err)
	local := &net.UnixAddr{Name: "s", Net: "unix"}
	remote := &net.TCPAddr{}
	tests := []struct {
		name string
		addr net.Addr
		path string
		want error
	}{
		{"a canonical host path over the local socket", local, canon, nil},
		{"a remote caller", remote, canon, access.ErrHostNeedsLocalTransport},
		{"the daemon's own state", local, filepath.Join(r.state, "x"), access.ErrDaemonState},
		{"a relative path", local, rel, problem.ErrInvalidArgument},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.WithValue(t.Context(), http.LocalAddrContextKey, tt.addr)

			require.ErrorIs(t, r.service.Admit(ctx, tt.path), tt.want)
		})
	}
}
