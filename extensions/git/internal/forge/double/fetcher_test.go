package double_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/avatar"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/double"
)

type fetcherFetchCase struct {
	name       string
	script     func(*double.Fetcher)
	wantStatus int
	wantErr    error
	wantFailed bool
}

func (tc fetcherFetchCase) run(t *testing.T) {
	fetcher := double.NewFetcher()
	tc.script(fetcher)
	resp, err := fetcher.Fetch(avatar.FetchRequest{URL: double.AnaURL})
	if (err != nil) != tc.wantFailed || resp.Status != tc.wantStatus {
		t.Fatalf("Fetch = %+v, %v", resp, err)
	}
	if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
		t.Fatalf("err = %v, want %v", err, tc.wantErr)
	}
	if len(fetcher.Requests) != 1 || fetcher.Requests[0].URL != double.AnaURL {
		t.Fatalf("Requests = %+v", fetcher.Requests)
	}
}

func TestFetcherFetch(t *testing.T) {
	boom := errors.New("offline")
	tests := []fetcherFetchCase{
		{name: "unscripted url fails", script: func(*double.Fetcher) {}, wantFailed: true},
		{name: "image replies 200", script: func(f *double.Fetcher) { f.Image(double.AnaURL) }, wantStatus: 200},
		{
			name:       "failure wins over a reply",
			script:     func(f *double.Fetcher) { f.Image(double.AnaURL); f.Failures[double.AnaURL] = boom },
			wantErr:    boom,
			wantFailed: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
