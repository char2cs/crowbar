package setup_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/fixture/rootfix"
)

type logoCase struct {
	name  string
	Files map[string][]byte
	Owner []byte
	want  string
}

func (c logoCase) run(t *testing.T) {
	w := rootfix.NewWorld()
	w.Files = c.Files
	w.Owner = c.Owner
	w.Repo(t, "")
	if got := w.Get(rootfix.RepoKey).Spec.Style.Icon; got != c.want {
		t.Fatalf("icon = %q, want %q", got, c.want)
	}
	if c.want == "" {
		return
	}
	if got := string(w.Stored[0]); got != c.expectedImage() {
		t.Fatalf("stored = %q, want %q", got, c.expectedImage())
	}
}

func (c logoCase) expectedImage() string {
	if len(c.Files) > 0 {
		return "first"
	}
	return string(c.Owner)
}

func TestLogoCandidates(t *testing.T) {
	tests := []logoCase{
		{name: "the repository's logo", Files: map[string][]byte{"/work/app/logo.png": []byte("first")}, want: "image:1"},
		{
			name: "the first candidate wins",
			Files: map[string][]byte{
				"/work/app/src/assets/logo.png": []byte("late"),
				"/work/app/favicon.svg":         []byte("first"),
			},
			want: "image:1",
		},
		{name: "a nested candidate", Files: map[string][]byte{"/work/app/public/favicon.ico": []byte("first")}, want: "image:1"},
		{name: "an empty logo falls through to nothing", Files: map[string][]byte{"/work/app/logo.svg": nil}},
		{name: "a logo beats the avatar", Files: map[string][]byte{"/work/app/logo.svg": []byte("first")}, Owner: []byte("avatar"), want: "image:1"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
