package networkhost_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/networkhost"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witnet "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/net"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func (h *harness) network(
	grants grantBook,
	hosts ...string,
) (
	network *networkhost.Netimport,
) {
	return networkhost.NewNetimport(importOwner, h.gate(grants), hostList(hosts), h.broker)
}

func echo(
	w http.ResponseWriter,
	r *http.Request,
) {
	body, _ := io.ReadAll(r.Body)
	w.Header().Set("X-Seen", r.Header.Get("X-Send"))
	w.WriteHeader(http.StatusTeapot)
	_, _ = w.Write(append([]byte(r.Method+":"), body...))
}

func echoServer(
	t *testing.T,
) (
	server *httptest.Server,
	host string,
) {
	t.Helper()
	server = httptest.NewTLSServer(http.HandlerFunc(echo))
	t.Cleanup(server.Close)
	parsed, err := url.Parse(server.URL)
	require.NoError(t, err)
	return server, parsed.Hostname()
}

func TestNetImportFetchesGrantedHosts(t *testing.T) {
	server, host := echoServer(t)
	h := newHarness(t, server.Client(), memoryVault{})
	body := []byte("payload")
	req := witnet.Request{
		Method:  http.MethodPost,
		Url:     server.URL + "/path",
		Headers: []witabi.Tuple2[string, string]{{F0: "X-Send", F1: "yes"}},
		Body:    &body,
	}

	result, err := h.network(grantBook{"net:" + host: nil}, host).Fetch(h.ctx(), req)

	require.NoError(t, err)
	require.False(t, result.Failed)
	require.EqualValues(t, http.StatusTeapot, result.Ok.Status)
	require.Equal(t, "POST:payload", string(result.Ok.Body))
	require.Contains(t, result.Ok.Headers, witabi.Tuple2[string, string]{F0: "X-Seen", F1: "yes"})
}

func TestNetImportChecksTheHostGrantBeforeTheBroker(t *testing.T) {
	server, host := echoServer(t)
	tests := []struct {
		name       string
		url        string
		grants     grantBook
		want       wittypes.Error
		wantLeases int
	}{
		{name: "host not listed", url: server.URL, grants: grantBook{}, want: refused(notListed)},
		{name: "host waits for approval", url: server.URL, grants: grantBook{"net:" + host: needsApproval("net:" + host)}, want: needsApprovalWire("net:" + host), wantLeases: 1},
		{name: "malformed url", url: "http://[::1", grants: grantBook{}, want: wittypes.ErrorInvalid{Value: "malformed url"}},
		{name: "no host", url: "https:///path", grants: grantBook{}, want: wittypes.ErrorInvalid{Value: "url has no host"}},
		{name: "plain http is invalid", url: "http://" + host, grants: grantBook{"net:" + host: nil}, want: wittypes.ErrorInvalid{Value: "only https is allowed"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newHarness(t, server.Client(), memoryVault{})

			result, err := h.network(tt.grants, host).Fetch(h.ctx(), witnet.Request{Method: http.MethodGet, Url: tt.url})

			require.NoError(t, err)
			require.True(t, result.Failed)
			require.Equal(t, tt.want, result.Err)
			require.Len(t, h.leases.traces, tt.wantLeases)
		})
	}
}
