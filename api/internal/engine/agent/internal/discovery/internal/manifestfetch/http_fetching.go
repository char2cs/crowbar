package manifestfetch

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
)

const maxManifestBytes = 4 << 20

var errEmptyManifestURL = errors.New("agents: model manifest url is empty")

type httpFetching struct {
	client *http.Client
}

func NewHTTPFetcher(client *http.Client) HTTPFetcher {
	return &httpFetching{client: client}
}

func (f *httpFetching) Fetch(
	ctx context.Context,
	url string,
) (
	body []byte,
	err error,
) {
	if url == "" {
		return nil, errEmptyManifestURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("discovery: manifest request: %w", err)
	}
	resp, err := f.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("discovery: manifest fetch: %w", err)
	}
	defer func() { err = errors.Join(err, resp.Body.Close()) }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("discovery: manifest fetch: status %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, maxManifestBytes+1))
}
