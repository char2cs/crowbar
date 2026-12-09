package repoimport_test

import "testing"

type logoCase struct {
	name  string
	files map[string][]byte
	owner []byte
	want  string
}

func (c logoCase) run(t *testing.T) {
	w := newWorld()
	w.files = c.files
	w.owner = c.owner
	w.repo(t, "")
	if got := w.get(repoKey).Spec.Style.Icon; got != c.want {
		t.Fatalf("icon = %q, want %q", got, c.want)
	}
	if c.want == "" {
		return
	}
	if got := string(w.stored[0]); got != c.expectedImage() {
		t.Fatalf("stored = %q, want %q", got, c.expectedImage())
	}
}

func (c logoCase) expectedImage() string {
	if len(c.files) > 0 {
		return "first"
	}
	return string(c.owner)
}

func TestLogoCandidates(t *testing.T) {
	tests := []logoCase{
		{name: "the repository's logo", files: map[string][]byte{"/work/app/logo.png": []byte("first")}, want: "image:1"},
		{
			name: "the first candidate wins",
			files: map[string][]byte{
				"/work/app/src/assets/logo.png": []byte("late"),
				"/work/app/favicon.svg":         []byte("first"),
			},
			want: "image:1",
		},
		{name: "a nested candidate", files: map[string][]byte{"/work/app/public/favicon.ico": []byte("first")}, want: "image:1"},
		{name: "an empty logo falls through to nothing", files: map[string][]byte{"/work/app/logo.svg": nil}},
		{name: "a logo beats the avatar", files: map[string][]byte{"/work/app/logo.svg": []byte("first")}, owner: []byte("avatar"), want: "image:1"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
