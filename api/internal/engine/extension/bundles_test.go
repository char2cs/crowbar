package extension_test

import (
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/extui"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

var _ extui.Bundles = (*extension.Extension)(nil)

func TestBundlesOpen(t *testing.T) {
	r := newRig(t)
	r.install(t)

	file, err := r.ext.Open(demoID, "index.html")

	require.NoError(t, err)
	content, err := io.ReadAll(file)
	require.NoError(t, err)
	require.NoError(t, file.Close())
	assert.Equal(t, "<html></html>", string(content))
}

func TestBundlesOpenRefusesAnEscapingPath(t *testing.T) {
	r := newRig(t)
	r.install(t)

	_, err := r.ext.Open(demoID, "../crowbar.extension.yaml")

	require.ErrorIs(t, err, fault.ErrInvalid)
}

func TestBundlesUIDigest(t *testing.T) {
	r := newRig(t)
	r.install(t)

	digest, err := r.ext.UIDigest(demoID)

	require.NoError(t, err)
	assert.Contains(t, digest, "ui/index.html")
	assert.Len(t, digest, 1)
}
