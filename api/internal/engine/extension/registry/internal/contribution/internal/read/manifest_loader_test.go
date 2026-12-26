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

type testReadDigestsPagesCase struct {
	name    string
	old     string
	new     string
	changes bool
}

const (
	indexLine   = "ui/index.html: 88636d2769930e3e701c64fbf0ef7d46810b89d9798446fee7e9c2d47597ddf8"
	assetLine   = "ui/assets/changes.js: 7d81406610930147cfbf243dbf75a1b4c5f5fc7f78335f942be64dc81c73dba4"
	runtimeLine = "extension.wasm: 62d720f3a0aa277e7fabc0b9b97bcc085ac892a03fc054c59bf759d0f7fc90e9"
	otherSum    = "0000000000000000000000000000000000000000000000000000000000000000"
)

func uiDigestOf(
	t *testing.T,
	manifest []byte,
) string {
	t.Helper()
	offer, _, _, err := read.NewLoader(pack{manifest: manifest}).Read(unpack.Result{ID: gitID})
	require.NoError(t, err)
	return offer.Entry.UIDigest
}

func TestReadDigestsThePageFiles(t *testing.T) {
	tests := []testReadDigestsPagesCase{
		{name: "same manifest", old: indexLine, new: indexLine},
		{name: "a page file changed", old: indexLine, new: "ui/index.html: " + otherSum, changes: true},
		{name: "an asset changed", old: assetLine, new: "ui/assets/changes.js: " + otherSum, changes: true},
		{name: "a page file renamed", old: "ui/assets/changes.js:", new: "ui/assets/other.js:", changes: true},
		{name: "a page file added", old: indexLine, new: indexLine + "\n  ui/more.js: " + otherSum, changes: true},
		{name: "page files listed in another order", old: indexLine + "\n  " + assetLine, new: assetLine + "\n  " + indexLine},
		{name: "a file outside the page changed", old: runtimeLine, new: "extension.wasm: " + otherSum},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testReadDigestsPagesCase) run(
	t *testing.T,
) {
	raw, err := os.ReadFile(fixture)
	require.NoError(t, err)
	before := uiDigestOf(t, raw)

	after := uiDigestOf(t, manifestWith(t, tt.old, tt.new))

	assert.Regexp(t, `^sha256:[0-9a-f]{64}$`, before)
	assert.Equal(t, tt.changes, before != after, "digest changed")
}

const pageless = `manifest: 1
id: git
name: Git
version: 1.0.0
author: Crowbar
description: No page.
world: crowbar:extension/extension@1.0.0
wasm: extension.wasm
files:
  extension.wasm: 62d720f3a0aa277e7fabc0b9b97bcc085ac892a03fc054c59bf759d0f7fc90e9
`

func TestReadDigestIsEmptyWithoutAPage(t *testing.T) {
	assert.Empty(t, uiDigestOf(t, []byte(pageless)))
}
