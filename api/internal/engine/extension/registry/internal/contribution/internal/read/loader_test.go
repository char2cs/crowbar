package read_test

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/read"
)

const (
	gitID   = extension.ID("git")
	fixture = "../../../manifest/testdata/git.yaml"
)

var errMissing = errors.New("missing")

type pack struct {
	manifest []byte
	files    map[string][]byte
	missing  string
	err      error
}

func (p pack) Manifest(
	extension.ID,
) (
	[]byte,
	error,
) {
	return p.manifest, p.err
}

func (p pack) File(
	_ extension.ID,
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
	old string,
	replacement string,
) []byte {
	t.Helper()
	raw, err := os.ReadFile(fixture)
	require.NoError(t, err)
	text := string(raw)
	require.Contains(t, text, old)
	return []byte(strings.Replace(text, old, replacement, 1))
}

func TestReadBuildsTheOfferAndTheAsk(t *testing.T) {
	raw, err := os.ReadFile(fixture)
	require.NoError(t, err)

	offer, declared, storage, err := read.NewLoader(pack{manifest: raw}).Read(unpack.Result{ID: gitID})

	require.NoError(t, err)
	assert.Equal(t, gitID, offer.ID)
	assert.Equal(t, "Git", offer.Entry.Name)
	assert.Equal(t, 1, storage)
	assert.Contains(t, offer.Templates, "git")
	assert.NotEmpty(t, declared.Capabilities)
	assert.Len(t, offer.Tools, 8)
}

type testReadRefusesCase struct {
	name string
	pack pack
	want error
}

func TestReadRefuses(t *testing.T) {
	tests := []testReadRefusesCase{
		{"manifest unreadable", pack{err: errMissing}, errMissing},
		{"manifest rejected", pack{manifest: []byte("manifest: 1\n")}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testReadRefusesCase) run(
	t *testing.T,
) {
	_, _, _, err := read.NewLoader(tt.pack).Read(unpack.Result{ID: gitID})

	require.Error(t, err)
	if tt.want != nil {
		require.ErrorIs(t, err, tt.want)
	}
}
