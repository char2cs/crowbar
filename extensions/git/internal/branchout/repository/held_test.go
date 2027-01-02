package repository_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout/repository"
)

type picking struct {
	name      string
	held      repository.Held
	requested string
	want      string
	wantErr   string
}

func (tc picking) run(t *testing.T) {
	got, err := tc.held.Pick(tc.requested)
	if tc.wantErr == "" && err != nil {
		t.Fatalf("Pick: %v", err)
	}
	if tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
		t.Fatalf("Pick = %v, want %q", err, tc.wantErr)
	}
	if got.Key != tc.want {
		t.Fatalf("Pick = %q, want %q", got.Key, tc.want)
	}
}

func TestPick(t *testing.T) {
	app := repository.Repository{Key: "repo:/app", Label: "app", Root: "/app"}
	web := repository.Repository{Key: "repo:/web", Label: "web", Root: "/web"}
	tests := []picking{
		{name: "none", wantErr: "not in a repository"},
		{name: "the only one", held: repository.Held{app}, want: app.Key},
		{name: "several", held: repository.Held{app, web}, wantErr: "several: app, web."},
		{name: "the requested one", held: repository.Held{app, web}, requested: web.Key, want: web.Key},
		{name: "a requested one that is gone", held: repository.Held{app}, requested: web.Key, wantErr: "not in this space"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
