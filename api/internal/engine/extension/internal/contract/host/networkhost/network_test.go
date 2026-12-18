package networkhost_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/gate/gatetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/foldertest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/networkhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/processhost/processtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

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
	h := gatetest.NewHarness(t, server.Client(), gatetest.MemoryVault{})
	body := []byte("payload")
	req := runtime.NetRequest{
		Method:  http.MethodPost,
		Url:     server.URL + "/path",
		Headers: []runtime.Tuple2[string, string]{{F0: "X-Send", F1: "yes"}},
		Body:    &body,
	}

	result, err := networkOf(h, gatetest.GrantBook{"net:" + host: nil}, host).Fetch(h.Ctx(), req)

	require.NoError(t, err)
	require.False(t, result.Failed)
	require.EqualValues(t, http.StatusTeapot, result.Ok.Status)
	require.Equal(t, "POST:payload", string(result.Ok.Body))
	require.Contains(t, result.Ok.Headers, runtime.Tuple2[string, string]{F0: "X-Seen", F1: "yes"})
}

func TestNetImportChecksTheHostGrantBeforeTheBroker(t *testing.T) {
	server, host := echoServer(t)
	tests := []struct {
		name       string
		url        string
		grants     gatetest.GrantBook
		want       runtime.Error
		wantLeases int
	}{
		{name: "host not listed", url: server.URL, grants: gatetest.GrantBook{}, want: foldertest.Refused(gatetest.NotListed)},
		{name: "host waits for approval", url: server.URL, grants: gatetest.GrantBook{"net:" + host: gatetest.NeedsApproval("net:" + host)}, want: processtest.NeedsApprovalWire("net:" + host), wantLeases: 1},
		{name: "malformed url", url: "http://[::1", grants: gatetest.GrantBook{}, want: runtime.ErrorInvalid{Value: "malformed url"}},
		{name: "no host", url: "https:///path", grants: gatetest.GrantBook{}, want: runtime.ErrorInvalid{Value: "url has no host"}},
		{name: "plain http is invalid", url: "http://" + host, grants: gatetest.GrantBook{"net:" + host: nil}, want: runtime.ErrorInvalid{Value: "only https is allowed"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := gatetest.NewHarness(t, server.Client(), gatetest.MemoryVault{})

			result, err := networkOf(h, tt.grants, host).Fetch(h.Ctx(), runtime.NetRequest{Method: http.MethodGet, Url: tt.url})

			require.NoError(t, err)
			require.True(t, result.Failed)
			require.Equal(t, tt.want, result.Err)
			require.Len(t, h.Leases.Traces, tt.wantLeases)
		})
	}
}

func networkOf(
	h *gatetest.Harness,
	grants gatetest.GrantBook,
	hosts ...string,
) (
	network *networkhost.Network,
) {
	return networkhost.New(gatetest.ImportOwner, h.Gate(grants), gatetest.HostList(hosts), h.Broker)
}
