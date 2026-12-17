package contribution_test

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
)

const (
	gitID   = domain.ExtensionID("git")
	fixture = "../manifest/testdata/git.yaml"
	views   = "views:    []"
)

var errMissing = errors.New("missing")

type edit struct {
	old         string
	replacement string
}

type pack struct {
	manifest []byte
	missing  string
	files    map[string][]byte
	err      error
}

func (p pack) Manifest(
	domain.ExtensionID,
) (
	[]byte,
	error,
) {
	return p.manifest, p.err
}

func (p pack) File(
	_ domain.ExtensionID,
	name string,
) (
	[]byte,
	error,
) {
	if name == p.missing {
		return nil, errMissing
	}
	if body, held := p.files[name]; held {
		return body, nil
	}
	return []byte("schema:" + name), nil
}

func manifestWith(
	t *testing.T,
	edits ...edit,
) []byte {
	t.Helper()
	raw, err := os.ReadFile(fixture)
	require.NoError(t, err)
	text := string(raw)
	for _, change := range edits {
		require.Contains(t, text, change.old)
		text = strings.Replace(text, change.old, change.replacement, 1)
	}
	return []byte(text)
}

func read(
	t *testing.T,
	edits ...edit,
) (
	contribution.Offer,
	grant.Ask,
) {
	t.Helper()
	got, ask, _, err := contribution.NewReader(pack{manifest: manifestWith(t, edits...)}).Read(bundle.Unpacked{ID: gitID})
	require.NoError(t, err)
	return got, ask
}

func TestRead(t *testing.T) {
	reader := contribution.NewReader(pack{manifest: manifestWith(t)})

	got, _, storage, err := reader.Read(bundle.Unpacked{ID: gitID})

	require.NoError(t, err)
	assert.Equal(t, gitID, got.ID)
	assert.Equal(t, "git", got.Entry.ID)
	assert.Equal(t, "Git", got.Entry.Name)
	assert.Equal(t, "Crowbar", got.Entry.Author)
	assert.Equal(t, 1, storage)
	assert.Empty(t, got.Provides)
	assert.Empty(t, got.Uses)
}

func TestRead_Refuses(t *testing.T) {
	tests := []struct {
		name string
		pack pack
		want error
	}{
		{name: "manifest unreadable", pack: pack{err: errMissing}, want: errMissing},
		{name: "tool schema missing", pack: pack{manifest: manifestWith(t), missing: "tools/branch_out.schema.json"}, want: errMissing},
		{name: "event schema missing", pack: pack{manifest: manifestWith(t), missing: "events/review-changed.schema.json"}, want: errMissing},
		{name: "manifest rejected", pack: pack{manifest: []byte("manifest: 1\n")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, _, err := contribution.NewReader(tt.pack).Read(bundle.Unpacked{ID: gitID})

			require.Error(t, err)
			assert.Equal(t, tt.want != nil, errors.Is(err, tt.want))
		})
	}
}
