package client_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
)

const (
	goodCode = "ABCD-1234"
	token    = "tok-1"
)

func pairingMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/v0/pair", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		var body struct{ Code, Name string }
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.Code != goodCode {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"data":{"token":"` + token + `","clientId":"c1"}}`))
	})
	mux.HandleFunc("/v0/whoami", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		reply := map[string]map[string]string{"data": {
			"auth": r.Header.Get("Authorization"),
			"q":    r.URL.Query().Get("q"),
			"mark": r.Header.Get("Crowbar-Discard-Work"),
		}}
		_ = json.NewEncoder(w).Encode(reply)
	})
	return mux
}

func serve(
	t *testing.T,
	handler http.Handler,
) client.Endpoint {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	endpoint, err := client.NewEndpoint(server.URL)
	require.NoError(t, err)
	return endpoint
}

func redeem(code string) binding.Request {
	body, _ := json.Marshal(map[string]string{"code": code, "name": "flows"})
	return binding.Request{Method: http.MethodPost, Path: "/v0/pair", Body: body}
}

func TestPair(t *testing.T) {
	paired, err := client.Pair(context.Background(), serve(t, pairingMux()), redeem(goodCode))
	require.NoError(t, err)
	t.Cleanup(paired.Close)
	require.Equal(t, token, paired.Token())
	require.Equal(t, "c1", paired.ClientID())
}

func TestPair_WrongCodeRefused(t *testing.T) {
	_, err := client.Pair(context.Background(), serve(t, pairingMux()), redeem("nope"))
	require.ErrorIs(t, err, client.ErrPairRefused)
}

func TestPaired_DoSendsTheKeptToken(t *testing.T) {
	paired, err := client.Pair(context.Background(), serve(t, pairingMux()), redeem(goodCode))
	require.NoError(t, err)
	t.Cleanup(paired.Close)
	response, err := paired.Do(context.Background(), binding.Request{
		Method: http.MethodGet, Path: "/v0/whoami", Query: map[string][]string{"q": {"1"}},
		Header: http.Header{"Crowbar-Discard-Work": {"yes"}},
	})
	require.NoError(t, err)
	var got struct{ Auth, Q, Mark string }
	require.NoError(t, response.Data(&got))
	require.Equal(t, "Bearer "+token, got.Auth)
	require.Equal(t, "1", got.Q)
	require.Equal(t, "yes", got.Mark)
}

func TestPair_TransportFailure(t *testing.T) {
	endpoint, err := client.NewEndpoint("http://127.0.0.1:1")
	require.NoError(t, err)
	_, err = client.Pair(context.Background(), endpoint, redeem(goodCode))
	require.Error(t, err)
}

func TestLocalSendsNoCredentials(t *testing.T) {
	endpoint := serve(t, pairingMux())
	local := client.Local(endpoint)
	t.Cleanup(local.Close)
	response, err := local.Do(context.Background(), binding.Request{Method: http.MethodGet, Path: "/v0/whoami"})
	require.NoError(t, err)
	var seen struct{ Auth string }
	require.NoError(t, response.Data(&seen))
	require.Empty(t, seen.Auth)
	require.Empty(t, local.Token())
}
