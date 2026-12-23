//go:build testhooks

package outage_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/cmd/crowbar/serve/internal/hook/internal/outage"
)

func TestFront_AnswersAPlainRequestForTheStreamWhileDropping(
	t *testing.T,
) {
	socket := daemonSocket(t)
	t.Setenv(outage.Env, "1")
	_, err := outage.Front(t.Context(), socket)
	require.NoError(t, err)
	client := &http.Client{Transport: &http.Transport{DialContext: dialer(socket)}}
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://crowbar.local/v1/spaces", http.NoBody)
	require.NoError(t, err)
	response, err := client.Do(request)
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())
	assert.Equal(t, http.StatusAccepted, response.StatusCode)
}
