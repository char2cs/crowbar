package read_test

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/read"
)

const (
	gitID   = domain.ExtensionID("git")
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

	offer, declared, storage, err := read.NewReader(pack{manifest: raw}).Read(bundle.Unpacked{ID: gitID})

	require.NoError(t, err)
	assert.Equal(t, gitID, offer.ID)
	assert.Equal(t, "Git", offer.Entry.Name)
	assert.Equal(t, 1, storage)
	assert.Contains(t, offer.Templates, "git")
	assert.NotEmpty(t, declared.Capabilities)
	assert.Len(t, offer.Tools, 8)
}

func TestReadRefuses(t *testing.T) {
	tests := []struct {
		name string
		pack pack
		want error
	}{
		{"manifest unreadable", pack{err: errMissing}, errMissing},
		{"manifest rejected", pack{manifest: []byte("manifest: 1\n")}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, _, err := read.NewReader(tt.pack).Read(bundle.Unpacked{ID: gitID})

			require.Error(t, err)
			if tt.want != nil {
				require.ErrorIs(t, err, tt.want)
			}
		})
	}
}
