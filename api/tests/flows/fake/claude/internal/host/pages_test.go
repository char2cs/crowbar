package host_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/host"
)

func read(
	t *testing.T,
	url string,
) (
	string,
	error,
) {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, http.NoBody)
	require.NoError(t, err)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return "", err
	}
	body, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	return string(body), response.Body.Close()
}

func TestEveryPageIsServedUntilTheyClose(t *testing.T) {
	var served host.Pages
	pages := []string{"<p>one</p>", "<p>two</p>"}
	urls := make([]string, 0, len(pages))
	for _, page := range pages {
		url, err := served.Serve(context.Background(), page)
		require.NoError(t, err)
		urls = append(urls, url)
	}
	for at, url := range urls {
		shown, err := read(t, url)
		require.NoError(t, err)
		require.Equal(t, pages[at], shown)
	}
	require.NoError(t, served.Close())
	for _, url := range urls {
		_, err := read(t, url)
		require.Error(t, err)
	}
}
