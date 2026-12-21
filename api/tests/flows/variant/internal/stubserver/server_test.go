package stubserver_test

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/stubserver"
)

func send(
	t *testing.T,
	server *httptest.Server,
	method string,
	path string,
	body string,
) (
	int,
	string,
) {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), method, server.URL+path, strings.NewReader(body))
	require.NoError(t, err)
	response, err := server.Client().Do(request)
	require.NoError(t, err)
	defer func() { require.NoError(t, response.Body.Close()) }()
	var data [4096]byte
	count, _ := response.Body.Read(data[:])
	return response.StatusCode, string(data[:count])
}

func TestServerRoutes(t *testing.T) {
	tests := []struct {
		name       string
		refuse     bool
		envelope   bool
		method     string
		path       string
		body       string
		wantStatus int
		wantBody   string
		wantRoute  string
	}{
		{"pair", false, false, "POST", "/pair", "", 200, "tok", "pair"},
		{"pair refused", true, false, "POST", "/pair", "", 403, "", "pair"},
		{"extension verb", false, false, "POST", "/ext/sample/enable", "", 200, "data", "enable:sample"},
		{"broken extension", false, false, "POST", "/ext/broken/enable", "", 500, "", "enable:broken"},
		{"permissions", false, false, "GET", "/permissions", "", 200, "needs-approval", ""},
		{"approval", false, false, "POST", "/permissions", `{"extension":"workflow","grant":"mcp"}`, 200, "data", "approve:workflow:mcp"},
		{"space", false, false, "POST", "/spaces", `{"name":"main","path":"/p"}`, 200, `"root":"/p"`, "space:main=/p"},
		{"space envelope", false, true, "POST", "/spaces", `{"name":"main","path":"/p"}`, 200, "operation", "space:main=/p"},
		{"thread", false, false, "POST", "/spaces/s1/threads", `{"provider":"scripted","id":"t1"}`, 200, `"id":"t1"`, "thread:s1:scripted:t1"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var failures []error
			s := &stubserver.Server{Refuse: tc.refuse, Envelope: tc.envelope, Report: collectFailures(&failures)}
			server := httptest.NewServer(s.Serve())
			t.Cleanup(server.Close)
			status, body := send(t, server, tc.method, tc.path, tc.body)
			require.Equal(t, tc.wantStatus, status)
			require.Contains(t, body, tc.wantBody)
			require.Empty(t, failures)
			requireRoute(t, s, tc.wantRoute)
		})
	}
}

func TestServerFiltersSeenRoutes(t *testing.T) {
	s := &stubserver.Server{}
	for _, route := range []string{"pair", "enable:a", "disable:b", "approve:c", "space:x=y", "pair"} {
		s.Route(route)
	}
	require.Len(t, s.Pairings(), 2)
	require.Equal(t, []string{"enable:a", "disable:b", "approve:c"}, s.ExtensionRoutes())
}

func TestServerCheckReportsOnlyUnexpectedErrors(t *testing.T) {
	var reported []string
	s := &stubserver.Server{Report: collectReports(&reported)}
	s.Check(nil)
	s.Check(net.ErrClosed)
	require.Empty(t, reported)
	s.Check(errors.New("unexpected"))
	require.Equal(t, []string{"stub server: unexpected"}, reported)
}

func collectFailures(
	failures *[]error,
) func(
	format string,
	args ...any,
) {
	return func(
		format string,
		args ...any,
	) {
		*failures = append(*failures, fmt.Errorf(format, args...))
	}
}

func collectReports(
	reported *[]string,
) func(
	format string,
	args ...any,
) {
	return func(
		format string,
		args ...any,
	) {
		*reported = append(*reported, fmt.Sprintf(format, args...))
	}
}

func requireRoute(
	t *testing.T,
	s *stubserver.Server,
	route string,
) {
	t.Helper()
	if route != "" {
		require.Equal(t, []string{route}, s.Seen())
	}
}
