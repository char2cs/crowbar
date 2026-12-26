package blob_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	contentblob "github.com/char2cs/crowbar/api/internal/adapter/blob"
	"github.com/char2cs/crowbar/api/internal/adapter/extension/blob"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/storage/changeset"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/storage"
)

var (
	_ storage.BlobReader = blob.Store(nil)
	_ storage.BlobWriter = blob.Store(nil)
)

const (
	git   domainextension.ID = "git"
	flow  domainextension.ID = "flow"
	state                    = "state/a"
)

type rig struct {
	blobs blob.Store
	db    *gorm.DB
	root  string
}

func open(t *testing.T) rig {
	t.Helper()
	db, err := sqlite.OpenDB(filepath.Join(t.TempDir(), "extension.db"))
	require.NoError(t, err)
	root := filepath.Join(t.TempDir(), "content")
	store, err := contentblob.Open(root, blob.Holds(db))
	require.NoError(t, err)
	blobs, err := blob.New(db, store, store)
	require.NoError(t, err)
	return rig{blobs: blobs, db: db, root: root}
}

func files(
	t *testing.T,
	root string,
) (
	count int,
) {
	t.Helper()
	entries, err := os.ReadDir(root)
	require.NoError(t, err)
	for _, item := range entries {
		if !item.IsDir() {
			count++
			continue
		}
		count += files(t, filepath.Join(root, item.Name()))
	}
	return count
}

func TestBlobs_PutThenGetIsPerOwner(t *testing.T) {
	ctx := context.Background()
	r := open(t)
	require.NoError(t, r.blobs.PutBlob(ctx, git, state, []byte("one")))
	require.NoError(t, r.blobs.PutBlob(ctx, flow, state, []byte("two")))

	tests := []struct {
		name  string
		owner domainextension.ID
		key   string
		want  []byte
		found bool
	}{
		{"first owner", git, state, []byte("one"), true},
		{"second owner", flow, state, []byte("two"), true},
		{"missing key", git, "state/b", nil, false},
		{"owner without blobs", "none", state, nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, found, err := r.blobs.GetBlob(ctx, tt.owner, tt.key)

			require.NoError(t, err)
			assert.Equal(t, tt.found, found)
			assert.Equal(t, tt.want, data)
		})
	}
}

func TestBlobs_PutOverwritesAndCollectsTheReplacedContent(t *testing.T) {
	ctx := context.Background()
	r := open(t)

	require.NoError(t, r.blobs.PutBlob(ctx, git, state, []byte("old")))
	require.NoError(t, r.blobs.PutBlob(ctx, git, state, []byte("new")))

	data, found, err := r.blobs.GetBlob(ctx, git, state)
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, []byte("new"), data)
	assert.Equal(t, 1, files(t, r.root))
}

func TestBlobs_ContentSharedByTwoKeysSurvivesOneDelete(t *testing.T) {
	ctx := context.Background()
	r := open(t)
	require.NoError(t, r.blobs.PutBlob(ctx, git, "a", []byte("same")))
	require.NoError(t, r.blobs.PutBlob(ctx, flow, "b", []byte("same")))

	require.NoError(t, r.blobs.DeleteBlob(ctx, git, "a"))

	data, found, err := r.blobs.GetBlob(ctx, flow, "b")
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, []byte("same"), data)
	require.NoError(t, r.blobs.DeleteBlob(ctx, flow, "b"))
	assert.Zero(t, files(t, r.root))
}

func TestBlobs_DeleteOfAMissingKeyIsANoOp(t *testing.T) {
	r := open(t)

	require.NoError(t, r.blobs.DeleteBlob(context.Background(), git, state))
}

func TestBlobs_EmptyDataIsStoredAsFound(t *testing.T) {
	ctx := context.Background()
	r := open(t)
	require.NoError(t, r.blobs.PutBlob(ctx, git, state, nil))

	data, found, err := r.blobs.GetBlob(ctx, git, state)

	require.NoError(t, err)
	assert.True(t, found)
	assert.Empty(t, data)
}

func TestBlobs_PutRefusesDataBeyondThePayloadLimit(t *testing.T) {
	r := open(t)

	err := r.blobs.PutBlob(context.Background(), git, state, make([]byte, contentblob.MaxPayloadBytes+1))

	require.ErrorIs(t, err, blob.ErrTooLarge)
}

func TestBlobs_ListReturnsTheOwnersKeysUnderAPrefixInOrder(t *testing.T) {
	ctx := context.Background()
	r := open(t)
	for _, key := range []string{"logs/2", "logs/1", "state/a", "log_x", "100%"} {
		require.NoError(t, r.blobs.PutBlob(ctx, git, key, []byte(key)))
	}
	require.NoError(t, r.blobs.PutBlob(ctx, flow, "logs/3", []byte("x")))

	tests := []struct {
		name   string
		prefix string
		want   []string
	}{
		{"prefix", "logs/", []string{"logs/1", "logs/2"}},
		{"everything", "", []string{"100%", "log_x", "logs/1", "logs/2", "state/a"}},
		{"wildcards are literal", "log_", []string{"log_x"}},
		{"percent is literal", "100%", []string{"100%"}},
		{"no match", "zzz", []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			keys, err := r.blobs.ListBlobs(ctx, git, tt.prefix)

			require.NoError(t, err)
			assert.Equal(t, tt.want, keys)
		})
	}
}

func schemaNames(
	t *testing.T,
	db *gorm.DB,
) (
	names []string,
) {
	t.Helper()
	require.NoError(t, db.Raw("SELECT name FROM sqlite_master WHERE name NOT LIKE 'sqlite_%' ORDER BY name").Scan(&names).Error)
	return names
}

func TestNewBlobsKeepsTheStoredSchemaNames(t *testing.T) {
	r := open(t)

	require.Equal(t, []string{"extension_blobs", "idx_extension_blobs_ref"}, schemaNames(t, r.db))
}

func TestHolds_AQuestionItCannotAnswerIsAnErrorNotAnUnheldBlob(
	t *testing.T,
) {
	r := open(t)
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := blob.Holds(r.db)(cancelled, []string{"sha256:any"})

	require.ErrorIs(t, err, context.Canceled)
}

type countedCollects struct {
	blob  contentblob.Store
	calls [][]string
}

func (c *countedCollects) Collect(
	ctx context.Context,
	refs ...string,
) error {
	c.calls = append(c.calls, refs)
	return c.blob.Collect(ctx, refs...)
}

func TestBlobs_PurgeAndReplaceHandTheirFilesOverTogether(
	t *testing.T,
) {
	r := open(t)
	store, err := contentblob.Open(filepath.Join(t.TempDir(), "content"))
	require.NoError(t, err)
	gc := &countedCollects{blob: store}
	blobs, err := blob.New(r.db, store, gc)
	require.NoError(t, err)
	owner := domainextension.ID("batched")
	written := []changeset.Blob{{Key: "a", Data: []byte("a")}, {Key: "b", Data: []byte("b")}}
	commit := func(write func(tx *gorm.DB) error) error { return r.db.Transaction(write) }

	require.NoError(t, blobs.Replace(t.Context(), owner, written, commit))
	require.NoError(t, blobs.Purge(t.Context(), owner))

	require.Len(t, gc.calls, 2)
	assert.Len(t, gc.calls[1], 2)
}
