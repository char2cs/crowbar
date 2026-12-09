package forge_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/forge"
)

const (
	anaURL      = "https://avatars.githubusercontent.com/ana?size=48"
	imageBase64 = "data:image/png;base64,aW1n"
)

type scriptedFetcher struct {
	responses map[string]forge.FetchResponse
	failures  map[string]error
	requests  []forge.FetchRequest
}

func newScriptedFetcher() *scriptedFetcher {
	return &scriptedFetcher{responses: map[string]forge.FetchResponse{}, failures: map[string]error{}}
}

func (f *scriptedFetcher) Fetch(req forge.FetchRequest) (
	resp forge.FetchResponse,
	err error,
) {
	f.requests = append(f.requests, req)
	if failure, failing := f.failures[req.URL]; failing {
		return forge.FetchResponse{}, failure
	}
	resp, scripted := f.responses[req.URL]
	if !scripted {
		return forge.FetchResponse{}, errors.New("unscripted fetch: " + req.URL)
	}
	return resp, nil
}

func (f *scriptedFetcher) image(url string) {
	f.responses[url] = forge.FetchResponse{Status: 200, ContentType: "image/png", Body: []byte("img")}
}

func TestAvatarDataURLFrom(t *testing.T) {
	cases := []struct {
		name       string
		setup      func(f *scriptedFetcher)
		want       string
		wantReason string
	}{
		{"image", func(f *scriptedFetcher) { f.image(anaURL) }, imageBase64, ""},
		{"missing content type defaults to png", func(f *scriptedFetcher) {
			f.responses[anaURL] = forge.FetchResponse{Status: 200, Body: []byte("img")}
		}, imageBase64, ""},
		{"other content type is kept", func(f *scriptedFetcher) {
			f.responses[anaURL] = forge.FetchResponse{Status: 200, ContentType: "image/svg+xml", Body: []byte("img")}
		}, "data:image/svg+xml;base64,aW1n", ""},
		{"not found", func(f *scriptedFetcher) { f.responses[anaURL] = forge.FetchResponse{Status: 404} }, "", "unexpected status"},
		{"too large", func(f *scriptedFetcher) {
			f.responses[anaURL] = forge.FetchResponse{Status: 200, Body: []byte(strings.Repeat("x", 2<<20+1))}
		}, "", "image too large"},
		{"transport failure", func(f *scriptedFetcher) { f.failures[anaURL] = errors.New("denied") }, "", "fetch failed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fetcher := newScriptedFetcher()
			tc.setup(fetcher)
			got, err := forge.NewAvatars(fetcher).DataURLFrom(anaURL)
			requireEqual(t, got, tc.want)
			requireEqual(t, avatarReason(err), tc.wantReason)
			requireEqual(t, fetcher.requests, []forge.FetchRequest{{URL: anaURL, Timeout: 10 * time.Second}})
		})
	}
}

func avatarReason(err error) string {
	var failure *forge.AvatarError
	if !errors.As(err, &failure) {
		return ""
	}
	return failure.Reason
}

func TestAvatarDataURLForLogin(t *testing.T) {
	cases := []struct {
		name         string
		login        string
		wantRequests []string
		wantReason   string
	}{
		{"plain login", "ana", []string{anaURL}, ""},
		{"escaped login", "a b/c", []string{"https://avatars.githubusercontent.com/a%20b%2Fc?size=48"}, ""},
		{"empty login", "", nil, "no avatar source"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fetcher := fetcherWithImages(tc.wantRequests)
			_, err := forge.NewAvatars(fetcher).DataURL(tc.login)
			requireEqual(t, avatarReason(err), tc.wantReason)
			requireEqual(t, requestedURLs(fetcher), tc.wantRequests)
		})
	}
}

func fetcherWithImages(urls []string) *scriptedFetcher {
	fetcher := newScriptedFetcher()
	for _, url := range urls {
		fetcher.image(url)
	}
	return fetcher
}

func requestedURLs(fetcher *scriptedFetcher) (urls []string) {
	for _, req := range fetcher.requests {
		urls = append(urls, req.URL)
	}
	return urls
}

func TestAvatarDataURLFromEmptySource(t *testing.T) {
	fetcher := newScriptedFetcher()
	_, err := forge.NewAvatars(fetcher).DataURLFrom("")
	requireEqual(t, avatarReason(err), "no avatar source")
	requireEqual(t, len(fetcher.requests), 0)
}

func TestAvatarAtTheSizeLimitIsAccepted(t *testing.T) {
	fetcher := newScriptedFetcher()
	fetcher.responses[anaURL] = forge.FetchResponse{Status: 200, Body: []byte(strings.Repeat("x", 2<<20))}
	got, err := forge.NewAvatars(fetcher).DataURLFrom(anaURL)
	requireNoError(t, err)
	requireEqual(t, strings.HasPrefix(got, "data:image/png;base64,"), true)
}
