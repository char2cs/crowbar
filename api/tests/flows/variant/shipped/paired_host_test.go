package shipped_test

import (
	"context"
	"encoding/pem"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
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
		{name: "no certificate", link: paired, spoil: loseCertificate, want: syscall.ENOTDIR},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			app, old := pairing(t, tc.link)
			spoiled(tc.spoil, &old)
			require.ErrorIs(t, shipped.PairedHost(context.Background(), tc.resolver, app, old), tc.want)
		})
	}
}

func loseCertificate(old *shipped.Old) {
	old.Cert = filepath.Join(old.Cert, "no")
}

func spoiled(
	spoil func(old *shipped.Old),
	old *shipped.Old,
) {
	if spoil != nil {
		spoil(old)
	}
}
