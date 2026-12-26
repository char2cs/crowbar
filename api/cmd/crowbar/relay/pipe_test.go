package relay

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type postCall struct {
	path string
	body map[string]any
}

var errBoom = errors.New("daemon down")

func recorder(
	responses ...string,
) (
	calls *[]postCall,
	post post,
) {
	calls = &[]postCall{}
	i := 0
	return calls, func(
		path string,
		body any,
	) (
		int,
		[]byte,
		error,
	) {
		raw, _ := json.Marshal(body)
		var m map[string]any
		_ = json.Unmarshal(raw, &m)
		*calls = append(*calls, postCall{path: path, body: m})
		if i >= len(responses) {
			return 200, []byte(`{"success":true,"data":{}}`), nil
		}
		r := responses[i]
		i++
		return 200, []byte(r), nil
	}
}

func testToken() (
	string,
	error,
) {
	return "TOK", nil
}

func failing(
	status int,
	raw string,
	err error,
) post {
	return func(
		string,
		any,
	) (
		int,
		[]byte,
		error,
	) {
		return status, []byte(raw), err
	}
}

func relayOnce(
	t *testing.T,
	post post,
	line string,
) (
	out string,
) {
	t.Helper()
	var buf bytes.Buffer

	require.NoError(t, runMCPRelay(strings.NewReader(line+"\n"), &buf, post, mcpPath("RELAY", "crw"), testToken))

	return buf.String()
}

func TestRelay_ForwardsEachLineAndWritesTheReply(
	t *testing.T,
) {
	calls, post := recorder(
		`{"success":true,"data":{"rpc":{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2025-11-25"}}}}`,
	)

	out := relayOnce(t, post, `{"jsonrpc":"2.0","id":1,"method":"initialize"}`)

	require.Len(t, *calls, 1)
	require.Equal(t, "/v1/relays/RELAY/mcp/crw", (*calls)[0].path)
	require.Equal(t, "TOK", (*calls)[0].body["token"])
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	require.Len(t, lines, 1)
	require.JSONEq(t, `{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2025-11-25"}}`, lines[0])
}

func TestRelay_HandsOnTheSessionItWasGiven(
	t *testing.T,
) {
	calls, post := recorder(
		`{"success":true,"data":{"rpc":{"id":0},"session":"s-1"}}`,
		`{"success":true,"data":{"rpc":{"id":1}}}`,
		`{"success":true,"data":{}}`,
		`{"success":true,"data":{"rpc":{"id":0},"session":"s-2"}}`,
	)
	message := `{"jsonrpc":"2.0","id":1,"method":"ping"}` + "\n"
	var out bytes.Buffer

	require.NoError(t, runMCPRelay(strings.NewReader(strings.Repeat(message, 5)), &out, post, "/p", testToken))

	sent := make([]any, 0, len(*calls))
	for _, call := range *calls {
		sent = append(sent, call.body["session"])
	}
	require.Equal(t, []any{"", "s-1", "s-1", "s-1", "s-2"}, sent)
}

func TestRelay_SkipsBlankLines(
	t *testing.T,
) {
	calls, post := recorder()
	var out bytes.Buffer
	in := strings.NewReader("\n   \n" + `{"jsonrpc":"2.0","id":1,"method":"ping"}` + "\n")

	require.NoError(t, runMCPRelay(in, &out, post, mcpPath("RELAY", "crw"), testToken))

	require.Len(t, *calls, 1)
}

func TestRelay_WritesNothingForANotification(
	t *testing.T,
) {
	notification := `{"jsonrpc":"2.0","method":"notifications/initialized"}`
	tests := []struct {
		name string
		post post
	}{
		{name: "accepted", post: failing(200, ``, nil)},
		{name: "the post fails", post: failing(0, "", errBoom)},
		{name: "the daemon refuses", post: failing(500, `{"success":false,"error":"tool surface not configured"}`, nil)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Empty(t, relayOnce(t, tt.post, notification))
		})
	}
}

func TestRelay_ARequestThatCannotBeServedBecomesAnRPCError(
	t *testing.T,
) {
	tests := []struct {
		name    string
		post    post
		id      int
		message string
	}{
		{name: "transport failure", post: failing(0, "", errBoom), id: 9, message: "daemon down"},
		{name: "non success status", post: failing(500, `{"success":false,"error":"x"}`, nil), id: 7, message: "500"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := relayOnce(t, tt.post, fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"tools/list"}`, tt.id))

			var resp struct {
				ID    int `json:"id"`
				Error struct {
					Code    int    `json:"code"`
					Message string `json:"message"`
				} `json:"error"`
			}
			require.NoError(t, json.Unmarshal([]byte(strings.TrimSpace(out)), &resp))
			require.Equal(t, tt.id, resp.ID)
			require.Equal(t, -32603, resp.Error.Code)
			require.Contains(t, resp.Error.Message, tt.message)
		})
	}
}

func TestRelay_MalformedLineStillGetsANullIDError(
	t *testing.T,
) {
	out := relayOnce(t, failing(0, "", errBoom), `{"jsonrpc":"2.0","id`)

	require.JSONEq(t,
		`{"jsonrpc":"2.0","id":null,"error":{"code":-32603,"message":"crowbar daemon unreachable: daemon down"}}`,
		strings.TrimSpace(out))
}

func TestRelay_AnUnreadableTokenFileBecomesAnRPCError(
	t *testing.T,
) {
	calls, post := recorder()
	var out bytes.Buffer
	in := strings.NewReader(`{"jsonrpc":"2.0","id":3,"method":"ping"}` + "\n")
	missing := filepath.Join(t.TempDir(), "gone.token")

	require.NoError(t, runMCPRelay(in, &out, post, "/p", func() (
		string,
		error,
	) {
		return readRunnerToken(missing)
	}))

	require.Empty(t, *calls, "nothing is posted without a token")
	require.Contains(t, out.String(), `"id":3`)
	require.Contains(t, out.String(), "read the runner token")
}

func TestRelay_ReadsTheTokenFileForEveryMessage(
	t *testing.T,
) {
	tokens := make(chan any, 2)
	post := func(
		_ string,
		body any,
	) (
		int,
		[]byte,
		error,
	) {
		payload, ok := body.(map[string]any)
		if !ok {
			return 0, nil, errors.New("the relay posted a body that is not an object")
		}
		tokens <- payload["token"]
		return 200, []byte(`{"success":true,"data":{}}`), nil
	}
	tokenFile := filepath.Join(t.TempDir(), "relay.token")
	require.NoError(t, os.WriteFile(tokenFile, []byte("BOOT-1\n"), 0o600))
	ping := `{"jsonrpc":"2.0","id":1,"method":"ping"}` + "\n"
	var out bytes.Buffer
	in, feed := io.Pipe()
	done := make(chan error, 1)
	go func() {
		done <- runMCPRelay(in, &out, post, mcpPath("RELAY", "crw"), func() (
			string,
			error,
		) {
			return readRunnerToken(tokenFile)
		})
	}()

	_, err := feed.Write([]byte(ping))
	require.NoError(t, err)
	require.Equal(t, "BOOT-1", <-tokens)
	require.NoError(t, os.WriteFile(tokenFile, []byte("BOOT-2\n"), 0o600))
	_, err = feed.Write([]byte(ping))
	require.NoError(t, err)
	require.Equal(t, "BOOT-2", <-tokens)
	require.NoError(t, feed.Close())
	require.NoError(t, <-done)
}
