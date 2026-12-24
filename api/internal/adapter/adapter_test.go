package adapter

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
	extblob "github.com/char2cs/crowbar/api/internal/adapter/extension/blob"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

func homeWithDirs(
	t *testing.T,
) home.Home {
	t.Helper()
	h, err := home.At(t.TempDir())
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(h.Events(), 0o750))
	require.NoError(t, os.MkdirAll(h.Store(), 0o750))
	return h
}

func blockWithDir(
	t *testing.T,
	path string,
) {
	t.Helper()
	require.NoError(t, os.MkdirAll(path, 0o750))
}

func blockWithFile(
	t *testing.T,
	path string,
) {
	t.Helper()
	require.NoError(t, os.WriteFile(path, nil, 0o600))
}

func TestOpenContainer_FailureNamesTheOwner(t *testing.T) {
	tests := []struct {
		name  string
		rel   string
		block func(*testing.T, string)
		want  string
	}{
		{name: "space", rel: "state/store/space.db", block: blockWithDir, want: "space store"},
		{name: "folder", rel: "state/store/folder.db", block: blockWithDir, want: "folder store"},
		{name: "agents", rel: "state/store/agents.db", block: blockWithDir, want: "agents store"},
		{name: "bus", rel: "state/store/bus.db", block: blockWithDir, want: "bus store"},
		{name: "blobs", rel: "state/content", block: blockWithFile, want: "blob store"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := homeWithDirs(t)
			path := filepath.Join(h.Root(), tc.rel)
			tc.block(t, path)

			c, err := openContainer(context.Background(), h, adapterOpts{clock: time.Now})

			require.Error(t, err)
			assert.Nil(t, c)
			assert.Contains(t, err.Error(), tc.want)
		})
	}
}

func TestOpenContainer_Success(t *testing.T) {
	h := homeWithDirs(t)

	c, err := openContainer(context.Background(), h, adapterOpts{clock: time.Now})

	require.NoError(t, err)
	t.Cleanup(func() { _ = c.Close() })
	assert.Equal(t, h, c.home)
	assert.NotNil(t, c.log)
	assert.NotNil(t, c.ledger)
	assert.NotNil(t, c.blobs)
	assert.NoFileExists(t, filepath.Join(h.State(), "view.db"))
	assert.NoFileExists(t, filepath.Join(h.Store(), "chat_ledger.db"))
}

func TestClose_PropagatesAStoreCloseError(t *testing.T) {
	c, err := New(WithHomeDir(t.TempDir()))
	require.NoError(t, err)
	opened, ok := c.(*adapter)
	require.True(t, ok)
	opened.closers = append(opened.closers, failingClose)

	assert.ErrorIs(t, c.Close(), errClose)
}

func TestOpenContainer_TheLogIsReadWhileWritersHoldEveryConnection(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	opened, err := New(WithHomeDir(t.TempDir()))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, opened.Close()) })
	writers, err := opened.Store(Bus).DB()
	require.NoError(t, err)
	for range writers.Stats().MaxOpenConnections {
		held, err := writers.Conn(ctx)
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, held.Close()) })
	}

	head, err := opened.Log().Head(ctx, "space")

	require.NoError(t, err)
	assert.Zero(t, head)
}

type blobUser func(
	t *testing.T,
	ref string,
) (
	name func(),
	forget func(),
)

func ledgerUser(
	opened Container,
) blobUser {
	return func(
		t *testing.T,
		ref string,
	) (
		func(),
		func(),
	) {
		t.Helper()
		name := func() {
			body := `{"toolId":"u1","phase":"post","resultRef":"` + ref + `"}`
			row := ledgerrow.Row{Kind: ledgerrow.KindToolCall, TurnID: "turn-1", Body: []byte(body)}
			_, _, err := opened.Ledger().Append(t.Context(), "t1", row)
			require.NoError(t, err)
		}
		return name, func() { require.NoError(t, opened.Ledger().Forget(t.Context(), "t1")) }
	}
}

func extensionUser(
	opened Container,
) blobUser {
	return func(
		t *testing.T,
		ref string,
	) (
		func(),
		func(),
	) {
		t.Helper()
		db := opened.Store(Extension)
		name := func() {
			require.NoError(t, db.Create(&extblob.Row{Owner: "ext", Name: "n", Ref: ref}).Error)
		}
		return name, func() { require.NoError(t, db.Where("owner = ?", "ext").Delete(&extblob.Row{}).Error) }
	}
}

func iconUser(
	opened Container,
) blobUser {
	return func(
		t *testing.T,
		ref string,
	) (
		func(),
		func(),
	) {
		t.Helper()
		db := opened.Store(Folder)
		name := func() {
			digest := strings.TrimPrefix(ref, blob.RefPrefix)
			require.NoError(t, db.Exec("INSERT INTO icon_refs VALUES ('f1', 's1', ?)", digest).Error)
		}
		return name, func() { require.NoError(t, db.Exec("DELETE FROM icon_refs").Error) }
	}
}

func deletesWhileAnotherNames(
	t *testing.T,
	opened Container,
	content string,
	deleter blobUser,
	holder blobUser,
) {
	t.Helper()
	ref, err := opened.Blobs().Put([]byte(content))
	require.NoError(t, err)
	nameFirst, forgetFirst := deleter(t, ref)
	nameSecond, forgetSecond := holder(t, ref)
	nameFirst()
	nameSecond()

	forgetFirst()
	require.NoError(t, opened.Blobs().Collect(t.Context(), ref))
	_, err = opened.Blobs().Get(ref)
	require.NoError(t, err)

	forgetSecond()
	require.NoError(t, opened.Blobs().Collect(t.Context(), ref))
	_, err = opened.Blobs().Get(ref)
	require.Error(t, err)
}

func TestBlobs_NoUsersDeleteRemovesBytesAnotherStillNames(
	t *testing.T,
) {
	opened, err := New(WithHomeDir(t.TempDir()))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, opened.Close()) })
	require.NoError(t, opened.Store(Extension).AutoMigrate(&extblob.Row{}))
	require.NoError(t, opened.Store(Folder).Exec("CREATE TABLE icon_refs (folder text PRIMARY KEY, space text, ref text)").Error)
	pairs := [][2]string{
		{"ledger", "extension"},
		{"ledger", "icon"},
		{"extension", "ledger"},
		{"extension", "icon"},
		{"icon", "ledger"},
		{"icon", "extension"},
	}
	users := map[string]blobUser{"ledger": ledgerUser(opened), "extension": extensionUser(opened), "icon": iconUser(opened)}
	for _, pair := range pairs {
		name := pair[0] + " deletes, " + pair[1] + " still names"
		t.Run(name, func(t *testing.T) {
			deletesWhileAnotherNames(t, opened, name, users[pair[0]], users[pair[1]])
		})
	}
}
