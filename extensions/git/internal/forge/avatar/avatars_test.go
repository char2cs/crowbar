package avatar_test

import (
	"errors"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"
	"strings"
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/double"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/avatar"
)

func TestOwnerAvatarURL(t *testing.T) {
	cases := []struct {
		name  string
		setup func(r *double.Rig)
		want  string
	}{
		{"github owner", func(r *double.Rig) {
			r.GithubSignedIn()
			r.Exec.Ok(double.GhOwnerCall, "https://avatars.githubusercontent.com/u/1?v=4\n")
		}, "https://avatars.githubusercontent.com/u/1?v=4"},
		{"gitlab namespace", func(r *double.Rig) {
			r.GitlabSignedIn()
			r.Exec.Ok("glab api projects/:id --jq .namespace.avatar_url", "https://gitlab.com/a.png\n")
		}, "https://gitlab.com/a.png"},
		{"lookup failure", func(r *double.Rig) { r.GithubSignedIn(); r.Exec.Exit(double.GhOwnerCall, "boom") }, ""},
		{"unparsable remote", func(r *double.Rig) {
			r.Exec.Ok(double.RemoteCall, "github.com")
			r.Exec.Ok(double.GhAuthCall, "")
		}, ""},
		{"signed out", func(r *double.Rig) {
			r.Exec.Ok(double.RemoteCall, double.GithubURL)
			r.Exec.Exit(double.GhAuthCall, "")
		}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := double.NewRig()
			tc.setup(r)
			expect.Equal(t, r.Forge.OwnerAvatarURL(double.Repo), tc.want)
		})
	}
}

func TestAvatarDataURLFrom(t *testing.T) {
	cases := []struct {
		name       string
		setup      func(f *double.Fetcher)
		want       string
		wantReason string
	}{
		{"image", func(f *double.Fetcher) { f.Image(double.AnaURL) }, double.ImageBase64, ""},
		{"missing content type defaults to png", func(f *double.Fetcher) {
			f.Responses[double.AnaURL] = avatar.FetchResponse{Status: 200, Body: []byte("img")}
		}, double.ImageBase64, ""},
		{"other content type is kept", func(f *double.Fetcher) {
			f.Responses[double.AnaURL] = avatar.FetchResponse{Status: 200, ContentType: "image/svg+xml", Body: []byte("img")}
		}, "data:image/svg+xml;base64,aW1n", ""},
		{"not found", func(f *double.Fetcher) { f.Responses[double.AnaURL] = avatar.FetchResponse{Status: 404} }, "", "unexpected status"},
		{"too large", func(f *double.Fetcher) {
			f.Responses[double.AnaURL] = avatar.FetchResponse{Status: 200, Body: []byte(strings.Repeat("x", 2<<20+1))}
		}, "", "image too large"},
		{"transport failure", func(f *double.Fetcher) { f.Failures[double.AnaURL] = errors.New("denied") }, "", "fetch failed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fetcher := double.NewFetcher()
			tc.setup(fetcher)
			got, err := avatar.NewAvatars(fetcher).DataURLFrom(double.AnaURL)
			expect.Equal(t, got, tc.want)
			expect.Equal(t, avatarReason(err), tc.wantReason)
			expect.Equal(t, fetcher.Requests, []avatar.FetchRequest{{URL: double.AnaURL, Timeout: 10 * time.Second}})
		})
	}
}

func avatarReason(err error) string {
	var failure *avatar.AvatarError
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
		{"plain login", "ana", []string{double.AnaURL}, ""},
		{"escaped login", "a b/c", []string{"https://avatars.githubusercontent.com/a%20b%2Fc?size=48"}, ""},
		{"empty login", "", nil, "no avatar source"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fetcher := fetcherWithImages(tc.wantRequests)
			_, err := avatar.NewAvatars(fetcher).DataURL(tc.login)
			expect.Equal(t, avatarReason(err), tc.wantReason)
			expect.Equal(t, requestedURLs(fetcher), tc.wantRequests)
		})
	}
}

func fetcherWithImages(urls []string) *double.Fetcher {
	fetcher := double.NewFetcher()
	for _, url := range urls {
		fetcher.Image(url)
	}
	return fetcher
}

func requestedURLs(fetcher *double.Fetcher) (urls []string) {
	for _, req := range fetcher.Requests {
		urls = append(urls, req.URL)
	}
	return urls
}

func TestAvatarDataURLFromEmptySource(t *testing.T) {
	fetcher := double.NewFetcher()
	_, err := avatar.NewAvatars(fetcher).DataURLFrom("")
	expect.Equal(t, avatarReason(err), "no avatar source")
	expect.Equal(t, len(fetcher.Requests), 0)
}

func TestAvatarAtTheSizeLimitIsAccepted(t *testing.T) {
	fetcher := double.NewFetcher()
	fetcher.Responses[double.AnaURL] = avatar.FetchResponse{Status: 200, Body: []byte(strings.Repeat("x", 2<<20))}
	got, err := avatar.NewAvatars(fetcher).DataURLFrom(double.AnaURL)
	expect.NoError(t, err)
	expect.Equal(t, strings.HasPrefix(got, "data:image/png;base64,"), true)
}
