package seed_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/seed"
)

func staged(
	packages ...string,
) (
	files fstest.MapFS,
) {
	files = fstest.MapFS{}
	for _, name := range packages {
		files[name+".crowbar-ext"] = &fstest.MapFile{Data: []byte("zip of " + name)}
	}
	return files
}

type readCase struct {
	name    string
	index   string
	files   fstest.MapFS
	want    bundle.Bundle
	wantErr string
}

func TestRead(
	t *testing.T,
) {
	tests := []readCase{
		{
			name:  "one line for each, on or off, in the list's order",
			index: "git on 1.0.0 aa\nlantern off 0.2.0 bb\n", files: staged("git", "lantern"),
			want: bundle.Bundle{
				{ID: "git", OnAtStart: true, Package: []byte("zip of git")},
				{ID: "lantern", Package: []byte("zip of lantern")},
			},
		},
		{name: "blank lines are skipped", index: "\ngit on - -\n\n", files: staged("git"), want: bundle.Bundle{{ID: "git", OnAtStart: true, Package: []byte("zip of git")}}},
		{name: "an empty list carries nothing", files: staged()},
		{name: "a line without its four words", index: "git on\n", files: staged("git"), wantErr: "git on"},
		{name: "neither on nor off", index: "git maybe 1 aa\n", files: staged("git"), wantErr: "maybe"},
		{name: "a name that is no id", index: "../git on 1 aa\n", files: staged(), wantErr: "../git"},
		{name: "a name listed twice", index: "git on 1 aa\ngit off 1 aa\n", files: staged("git"), wantErr: "listed twice"},
		{name: "a package that was not staged", index: "git on 1 aa\n", files: staged(), wantErr: "git.crowbar-ext"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt readCase) run(
	t *testing.T,
) {
	read, err := seed.Read(tt.index, tt.files)

	if tt.wantErr != "" {
		require.ErrorContains(t, err, tt.wantErr)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, tt.want, read)
}
