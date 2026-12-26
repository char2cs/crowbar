package double

import (
	"errors"
	"net/http"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/avatar"
)

const (
	AnaURL      = "https://avatars.githubusercontent.com/ana?size=48"
	ImageBase64 = "data:image/png;base64,aW1n"
)

type Fetcher struct {
	Responses map[string]avatar.FetchResponse
	Failures  map[string]error
	Requests  []avatar.FetchRequest
}

func NewFetcher() *Fetcher {
	return &Fetcher{Responses: map[string]avatar.FetchResponse{}, Failures: map[string]error{}}
}

func (f *Fetcher) Fetch(req avatar.FetchRequest) (
	resp avatar.FetchResponse,
	err error,
) {
	f.Requests = append(f.Requests, req)
	if failure, failing := f.Failures[req.URL]; failing {
		return avatar.FetchResponse{}, failure
	}
	resp, scripted := f.Responses[req.URL]
	if !scripted {
		return avatar.FetchResponse{}, errors.New("unscripted fetch: " + req.URL)
	}
	return resp, nil
}

func (f *Fetcher) Image(url string) {
	f.Responses[url] = avatar.FetchResponse{Status: http.StatusOK, ContentType: "image/png", Body: []byte("img")}
}
