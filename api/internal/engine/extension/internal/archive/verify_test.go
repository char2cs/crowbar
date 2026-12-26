package archive_test

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/archive"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/layout"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
)

func digestOf(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

func TestVerify(t *testing.T) {
	spec := unpack.Spec{
		ID:      "demo",
		Version: "1.0.0",
		Wasm:    "demo.wasm",
		Files:   map[string]string{"demo.wasm": digestOf("wasm")},
	}
	good := map[string][]byte{"demo.wasm": []byte("wasm"), layout.ManifestName: []byte("m")}
	tests := []struct {
		name    string
		spec    func(unpack.Spec) unpack.Spec
		members map[string][]byte
		wantKey string
	}{
		{name: "matching", spec: func(s unpack.Spec) unpack.Spec { return s }, members: good},
		{
			name:    "unlisted file",
			spec:    func(s unpack.Spec) unpack.Spec { return s },
			members: map[string][]byte{"demo.wasm": []byte("wasm"), "extra": []byte("x")},
			wantKey: "extra",
		},
		{
			name:    "missing file",
			spec:    func(s unpack.Spec) unpack.Spec { return s },
			members: map[string][]byte{layout.ManifestName: []byte("m")},
			wantKey: "demo.wasm",
		},
		{
			name:    "changed file",
			spec:    func(s unpack.Spec) unpack.Spec { return s },
			members: map[string][]byte{"demo.wasm": []byte("other")},
			wantKey: "demo.wasm",
		},
		{
			name: "component not listed",
			spec: func(s unpack.Spec) unpack.Spec {
				s.Wasm = "other.wasm"
				return s
			},
			members: good,
			wantKey: "other.wasm",
		},
		{
			name: "unusable version",
			spec: func(s unpack.Spec) unpack.Spec {
				s.Version = "../1"
				return s
			},
			members: good,
			wantKey: "demo",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := archive.Verify(tt.spec(spec), tt.members)

			requireRejectedKey(t, err, tt.wantKey)
		})
	}
}

func requireRejectedKey(
	t *testing.T,
	err error,
	wantKey string,
) {
	t.Helper()
	if wantKey == "" {
		require.NoError(t, err)
		return
	}
	var rejected archive.Rejected
	require.ErrorAs(t, err, &rejected)
	assert.Equal(t, wantKey, rejected.Key)
}

func TestVerifyListing(t *testing.T) {
	spec := unpack.Spec{ID: "demo", Version: "1.0.0", Wasm: "x.wasm", Files: map[string]string{"x.wasm": "unchecked"}}

	require.NoError(t, archive.VerifyListing(spec, map[string][]byte{"x.wasm": nil}))
	require.ErrorIs(t, archive.VerifyListing(spec, map[string][]byte{}), archive.ErrRejected)
	require.ErrorIs(t, archive.VerifyListing(spec, map[string][]byte{"x.wasm": nil, "stray": nil}), archive.ErrRejected)
}
