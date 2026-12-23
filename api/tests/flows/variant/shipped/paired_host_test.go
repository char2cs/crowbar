package shipped_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/endpoint"
	"github.com/char2cs/crowbar/api/tests/flows/variant/shipped"
)

type oldHost struct {
	endpoint.Link
	status int
	body   string
	err    error
}

func (h oldHost) Do(
	context.Context,
	binding.Request,
) (
	client.Response,
	error,
) {
	return client.Response{Status: h.status, Body: []byte(h.body)}, h.err
}

type resolver struct {
	err error
}

func (r resolver) Resolve(
	_ daemon.APIVersion,
	action string,
	_ map[string]any,
) (
	binding.Request,
	error,
) {
	return binding.Request{Path: action}, r.err
}

func pairing(
	t *testing.T,
	link oldHost,
) (
	app sandbox.Home,
	old shipped.Old,
) {
	t.Helper()
	cert := filepath.Join(t.TempDir(), "cert.pem")
	require.NoError(t, os.WriteFile(cert, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: []byte("der")}), 0o600))
	app = sandbox.Home{Crowbar: t.TempDir(), Logs: t.TempDir()}
	return app, shipped.Old{Name: "old", Address: "https://127.0.0.1:4000", Cert: cert, Code: "123456", Link: link}
}

func TestPairedHostLeavesWhatTheShippedAppLeaves(t *testing.T) {
	app, old := pairing(t, oldHost{status: http.StatusOK, body: `{"data":{"token":"secret","clientId":"c1"}}`})
	require.NoError(t, shipped.PairedHost(context.Background(), resolver{}, app, old))
	hosts, err := os.ReadFile(filepath.Join(app.Crowbar, "shell", "hosts.json"))
	require.NoError(t, err)
	require.JSONEq(t, `{"version":1,"hosts":[{"id":"old","endpoint":"127.0.0.1:4000"}]}`, string(hosts))
	notes, err := os.ReadFile(filepath.Join(app.Crowbar, "shell", "host-notes.json"))
	require.NoError(t, err)
	secrets, err := desk.Secrets(app)
	require.NoError(t, err)
	require.Len(t, secrets, 1)
	require.Equal(t, "crowbar-desktop", secrets[0].Service)
	require.Equal(t, "old", secrets[0].Account)
	require.Contains(t, secrets[0].Value, `"token":"secret"`)
	require.Contains(t, string(notes), `"clientId":"c1"`)
	sum := sha256.Sum256([]byte("der"))
	require.Contains(t, string(notes), hex.EncodeToString(sum[:]))
}

func TestPairedHostRefusals(t *testing.T) {
	errBoom := errors.New("boom")
	paired := oldHost{status: http.StatusOK, body: `{"data":{"token":"secret","clientId":"c1"}}`}
	tests := []struct {
		name     string
		link     oldHost
		resolver resolver
		spoil    func(old *shipped.Old)
		want     error
	}{
		{name: "no such action", link: paired, resolver: resolver{err: errBoom}, want: errBoom},
		{name: "the host is unreachable", link: oldHost{err: errBoom}, want: errBoom},
		{name: "the code is refused", link: oldHost{status: http.StatusUnauthorized}, want: shipped.ErrNotPaired},
		{name: "no certificate", link: paired, spoil: func(old *shipped.Old) { old.Cert = filepath.Join(old.Cert, "no") }, want: nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			app, old := pairing(t, tc.link)
			if tc.spoil != nil {
				tc.spoil(&old)
			}
			err := shipped.PairedHost(context.Background(), tc.resolver, app, old)
			require.Error(t, err)
			if tc.want != nil {
				require.ErrorIs(t, err, tc.want)
			}
		})
	}
}
