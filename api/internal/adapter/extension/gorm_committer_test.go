package extension_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/extension"
	"github.com/char2cs/crowbar/api/internal/adapter/extension/blob"
	"github.com/char2cs/crowbar/api/internal/adapter/extension/document"
	"github.com/char2cs/crowbar/api/internal/adapter/extension/entry"
	adapterstore "github.com/char2cs/crowbar/api/internal/adapter/store"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/storage/changeset"
)

type handoffRow struct {
	Extension string `gorm:"primaryKey"`
}

type versioned struct {
	ID      domainextension.ID
	Version int
}

type commitRig struct {
	rig
	entries   entry.Store
	versions  document.Store[versioned, domainextension.ID]
	committer extension.Committer
}

func openCommit(
	t *testing.T,
) (
	c commitRig,
) {
	t.Helper()
	ctx := context.Background()
	c = commitRig{rig: open(t)}
	var err error
	c.entries, err = entry.New(c.db)
	require.NoError(t, err)
	c.versions, err = document.New(c.db, "records", func(v versioned) domainextension.ID { return v.ID })
	require.NoError(t, err)
	require.NoError(t, c.db.AutoMigrate(&handoffRow{}))
	c.committer = extension.NewCommitter(c.blobs, func(owner domainextension.ID) any {
		return &handoffRow{Extension: owner.String()}
	})
	_, err = c.entries.Set(ctx, git, "a", []byte("old"), nil)
	require.NoError(t, err)
	require.NoError(t, c.blobs.PutBlob(ctx, git, "icon", []byte("old icon")))
	require.NoError(t, c.blobs.PutBlob(ctx, git, "drop", []byte("dropped")))
	require.NoError(t, c.db.Create(&handoffRow{Extension: git.String()}).Error)
	require.NoError(t, c.versions.Save(ctx, versioned{ID: git, Version: 1}))
	return c
}

func (c commitRig) commit(
	ctx context.Context,
) error {
	changes := changeset.Changes{
		Entries: []changeset.Entry{{Key: "a", Value: []byte("new"), Revision: 4}},
		Blobs: []changeset.Blob{
			{Key: "drop", Deleted: true},
			{Key: "icon", Data: []byte("new icon")},
		},
	}
	return c.committer.Commit(ctx, git, changes, func(write func(native any) error) error {
		return c.versions.Atomically(ctx, stamped(ctx, write))
	})
}

func stamped(
	ctx context.Context,
	write func(native any) error,
) func(tx adapterstore.Tx[versioned, domainextension.ID]) error {
	return func(
		tx adapterstore.Tx[versioned, domainextension.ID],
	) error {
		if err := write(tx.Native()); err != nil {
			return err
		}
		return tx.Save(ctx, versioned{ID: git, Version: 2})
	}
}

type observed struct {
	value    string
	revision uint64
	icon     string
	dropped  bool
	handoffs int64
	version  int
	files    int
}

func (c commitRig) observe(
	t *testing.T,
) observed {
	t.Helper()
	ctx := context.Background()
	held, _, err := c.entries.Get(ctx, git, "a")
	require.NoError(t, err)
	icon, _, err := c.blobs.GetBlob(ctx, git, "icon")
	require.NoError(t, err)
	_, dropped, err := c.blobs.GetBlob(ctx, git, "drop")
	require.NoError(t, err)
	var handoffs int64
	require.NoError(t, c.db.Model(&handoffRow{}).Count(&handoffs).Error)
	record, err := c.versions.FindByKey(ctx, git)
	require.NoError(t, err)
	return observed{
		value: string(held.Value), revision: held.Revision, icon: string(icon), dropped: !dropped,
		handoffs: handoffs, version: record.Version, files: files(t, c.root),
	}
}

func TestCommitter_CommitsTheThreeWritesTogether(t *testing.T) {
	c := openCommit(t)

	require.NoError(t, c.commit(context.Background()))

	require.Equal(t, observed{value: "new", revision: 4, icon: "new icon", dropped: true, version: 2, files: 1}, c.observe(t))
}

func TestCommitter_AFailedWriteRollsBackAll(t *testing.T) {
	tests := []struct {
		name    string
		trigger string
	}{
		{"the entries", "BEFORE UPDATE ON extension_entries"},
		{"the blob rows", "BEFORE DELETE ON extension_blobs"},
		{"the handoff records", "BEFORE DELETE ON handoff_rows"},
		{"the version", "BEFORE UPDATE ON records"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := openCommit(t)
			before := c.observe(t)
			require.NoError(t, c.db.Exec("CREATE TRIGGER refuse "+tt.trigger+" BEGIN SELECT RAISE(ABORT, 'refused'); END").Error)

			err := c.commit(context.Background())

			require.ErrorContains(t, err, "refused")
			require.Equal(t, before, c.observe(t))
		})
	}
}

func TestCommitter_RefusesWhatIsNotATransaction(t *testing.T) {
	c := openCommit(t)

	err := c.committer.Commit(context.Background(), git, changeset.Changes{}, func(write func(native any) error) error {
		return write("nothing")
	})

	require.ErrorContains(t, err, "not *gorm.DB")
}

func TestCommitter_ChecksBlobsAsTheStoreDoes(t *testing.T) {
	c := openCommit(t)

	require.NoError(t, c.committer.Check("k", []byte("small")))
	require.True(t, errors.Is(c.committer.Check("k", make([]byte, 8<<20+1)), blob.ErrTooLarge))
}
