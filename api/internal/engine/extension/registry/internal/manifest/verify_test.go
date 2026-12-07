package manifest_test

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

const (
	toolSchemaPath  = "tools/branch_out.schema.json"
	eventSchemaPath = "events/review-changed.schema.json"
	wasmPath        = "extension.wasm"
	indexPath       = "ui/index.html"
	oversizedSchema = 16*1024 + 1
)

type tampering struct {
	name    string
	path    string
	content []byte
	remove  bool
	relist  bool
	wantKey string
}

func digestOf(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

func contentOf(name string) []byte {
	if strings.HasSuffix(name, ".schema.json") {
		return []byte(`{"type":"object"}`)
	}
	return []byte("content of " + name)
}

func packageOf(t *testing.T) (
	parsed manifest.Manifest,
	archive map[string][]byte,
) {
	t.Helper()
	parsed, err := manifest.Parse([]byte(gitManifest(t)))
	require.NoError(t, err)
	archive = map[string][]byte{}
	files := map[string]string{}
	for name := range parsed.Files {
		archive[name] = contentOf(name)
		files[name] = digestOf(archive[name])
	}
	parsed.Files = files
	return parsed, archive
}

func tamper(
	parsed manifest.Manifest,
	archive map[string][]byte,
	change tampering,
) {
	if change.remove {
		delete(archive, change.path)
		return
	}
	archive[change.path] = change.content
	if change.relist {
		parsed.Files[change.path] = digestOf(change.content)
	}
}

func TestVerify(t *testing.T) {
	tests := []tampering{
		{name: "complete package", path: wasmPath, content: contentOf(wasmPath)},
		{name: "manifest file beside the listed files", path: manifest.Filename, content: []byte("manifest")},
		{name: "extra file", path: "ui/extra.js", content: []byte("x"), wantKey: "ui/extra.js"},
		{name: "missing file", path: indexPath, remove: true, wantKey: indexPath},
		{name: "changed file", path: wasmPath, content: []byte("tampered"), wantKey: wasmPath},
		{name: "schema that is not JSON", path: eventSchemaPath, content: []byte("{"), relist: true, wantKey: eventSchemaPath},
		{name: "tool schema over sixteen kibibytes", path: toolSchemaPath, content: []byte(`"` + strings.Repeat("x", oversizedSchema) + `"`), relist: true, wantKey: toolSchemaPath},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			parsed, archive := packageOf(t)
			tamper(parsed, archive, tc)

			err := manifest.Verify(parsed, archive)

			requireOutcome(t, err, tc.wantKey)
		})
	}
}

func requireOutcome(
	t *testing.T,
	err error,
	wantKey string,
) {
	t.Helper()
	if wantKey == "" {
		require.NoError(t, err)
		return
	}
	require.ErrorIs(t, err, manifest.ErrBadPackage)
	var bad manifest.BadPackage
	require.ErrorAs(t, err, &bad)
	assert.Equal(t, wantKey, bad.Key)
}
