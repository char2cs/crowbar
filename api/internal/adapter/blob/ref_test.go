package blob_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
)

func TestValidRef_AcceptsOnlyTheRefsRowsCarry(t *testing.T) {
	ref, err := newStore(t).Put([]byte("payload"))
	require.NoError(t, err)
	digest := strings.TrimPrefix(ref, blob.RefPrefix)

	assert.True(t, blob.ValidRef(ref), "a ref Put hands out")
	for name, bad := range map[string]string{
		"bare hex":     digest,
		"upper case":   blob.RefPrefix + strings.ToUpper(digest),
		"short":        ref[:len(ref)-1],
		"long":         ref + "0",
		"other prefix": "sha1:" + digest,
		"a path":       blob.RefPrefix + "../" + digest[3:],
		"empty":        "",
	} {
		assert.False(t, blob.ValidRef(bad), name)
	}
}
