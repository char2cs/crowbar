package extension_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/extension"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/creator"
)

func TestThreadingPost_AFailedSendNamesTheThread(t *testing.T) {
	failure := errors.New("no runner")

	err := extension.New(extension.Deps{Runs: &posts{err: failure}}).Post(t.Context(), "t1", "hello")

	require.ErrorIs(t, err, failure)
	require.ErrorContains(t, err, "t1")
}

type writes struct {
	created []creator.Spec
}

func (w *writes) Create(
	_ context.Context,
	spec creator.Spec,
) (
	record.Record,
	error,
) {
	w.created = append(w.created, spec)
	return record.Record{}, nil
}

func (w *writes) Start(
	context.Context,
	string,
) (
	record.Record,
	error,
) {
	return record.Record{}, nil
}

func (w *writes) Delete(
	context.Context,
	string,
) (
	[]string,
	error,
) {
	return nil, nil
}

type madeBy string

func (madeBy) IsWorking(
	domainthread.ID,
) bool {
	return false
}

func (m madeBy) Get(
	_ context.Context,
	id string,
) (
	record.Record,
	error,
) {
	return record.Record{ID: id, CreatedBy: string(m)}, nil
}

func (m madeBy) List(
	_ context.Context,
	space string,
) (
	[]record.Record,
	error,
) {
	return []record.Record{{ID: "t1", SpaceID: space, CreatedBy: string(m)}, {ID: "t2", SpaceID: space}}, nil
}

type unmoved struct{}

func (unmoved) Summary(
	context.Context,
	string,
) (
	modelledger.Summary,
	error,
) {
	return modelledger.Summary{}, nil
}

func (unmoved) Summaries(
	context.Context,
	[]string,
) (
	map[string]modelledger.Summary,
	error,
) {
	return map[string]modelledger.Summary{}, nil
}

type rootFolder struct{}

func (rootFolder) FoldersIn(
	context.Context,
	string,
) (
	map[domainthread.ID]string,
	error,
) {
	return map[domainthread.ID]string{"t2": "f2"}, nil
}

func (rootFolder) OwnerOf(
	context.Context,
	domainthread.ID,
) (
	domainextension.ID,
	error,
) {
	return "", nil
}

func (rootFolder) FolderOf(
	context.Context,
	domainthread.ID,
) (
	string,
	error,
) {
	return "", nil
}

func (rootFolder) ThreadsIn(
	context.Context,
	domainextension.ID,
	string,
	folder.Key,
) (
	[]domainthread.ID,
	error,
) {
	return nil, nil
}

func (rootFolder) FolderID(
	context.Context,
	domainextension.ID,
	string,
	folder.Key,
) (
	string,
	error,
) {
	return "f1", nil
}

func (rootFolder) TargetID(
	context.Context,
	domainextension.ID,
	string,
	folder.Key,
) (
	string,
	error,
) {
	return "f1", nil
}

func (rootFolder) KeyOf(
	context.Context,
	string,
) (
	folder.Key,
	error,
) {
	return "", nil
}

func TestThreadingCreate_RecordsTheExtensionAsCreator(t *testing.T) {
	written := &writes{}
	built := extension.New(extension.Deps{Writer: written, Owned: rootFolder{}})

	_, err := built.Create(t.Context(), "git", threadview.Spec{SpaceID: "s1"})

	require.NoError(t, err)
	require.Len(t, written.created, 1)
	assert.Equal(t, "git", written.created[0].CreatedBy)
}

func TestThreadingGet_ReportsTheCreator(t *testing.T) {
	tests := []struct {
		name    string
		creator string
		want    domainextension.ID
	}{
		{name: "made by an extension", creator: "git", want: "git"},
		{name: "made by the user"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			built := extension.New(extension.Deps{Reader: madeBy(tc.creator), Folders: rootFolder{}, Ledger: unmoved{}})

			got, err := built.Get(t.Context(), "t1")

			require.NoError(t, err)
			assert.Equal(t, tc.want, got.CreatedBy)
		})
	}
}

type asking struct{}

func (asking) Summary(
	context.Context,
	string,
) (
	modelledger.Summary,
	error,
) {
	return modelledger.Summary{Asking: true}, nil
}

func (asking) Summaries(
	context.Context,
	[]string,
) (
	map[string]modelledger.Summary,
	error,
) {
	return map[string]modelledger.Summary{"t2": {Asking: true}}, nil
}

func TestThreadingGet_ReportsAThreadThatAsks(t *testing.T) {
	built := extension.New(extension.Deps{Reader: madeBy(""), Folders: rootFolder{}, Ledger: asking{}})

	got, err := built.Get(t.Context(), "t1")

	require.NoError(t, err)
	assert.True(t, got.Asking)
}

type movingTo string

func (m movingTo) Summary(
	context.Context,
	string,
) (
	modelledger.Summary,
	error,
) {
	return m.each([]string{"t1"})["t1"], nil
}

func (m movingTo) Summaries(
	_ context.Context,
	chatIDs []string,
) (
	map[string]modelledger.Summary,
	error,
) {
	return m.each(chatIDs), nil
}

func (m movingTo) each(
	chatIDs []string,
) (
	moving map[string]modelledger.Summary,
) {
	move := &runner.Move{Phase: runner.MoveRequested, RequestID: "m1", To: string(m)}
	moving = map[string]modelledger.Summary{}
	for _, id := range chatIDs {
		moving[id] = modelledger.Summary{PendingMove: move}
	}
	return moving
}

type unkeyed struct {
	rootFolder
	err error
}

func (u unkeyed) KeyOf(
	context.Context,
	string,
) (
	folder.Key,
	error,
) {
	return "", u.err
}

func TestThreadingGet_AThreadMovingWhereNoKeyNamesIsStillThere(t *testing.T) {
	broken := errors.New("disk")
	tests := []struct {
		name  string
		to    string
		err   error
		want  error
		moves *folder.Drop
	}{
		{name: "to the space root", err: problem.ErrNotFound, moves: &folder.Drop{At: folder.Placement{Order: folder.NoPosition}}},
		{name: "to a folder that is gone", to: "gone", err: problem.ErrNotFound, moves: &folder.Drop{At: folder.Placement{Folder: "gone", Order: folder.NoPosition}}},
		{name: "a folder that cannot be read", to: "f1", err: broken, want: broken},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			built := extension.New(extension.Deps{
				Reader:  madeBy("git"),
				Folders: rootFolder{},
				Ledger:  movingTo(tc.to),
				Owned:   unkeyed{err: tc.err},
			})

			got, err := built.Get(t.Context(), "t1")

			require.ErrorIs(t, err, tc.want)
			assert.Empty(t, got.PendingMove)
			assert.Equal(t, tc.moves, got.MovingTo)
		})
	}
}

type oneByOne struct {
	madeBy
	asking
}

func (oneByOne) Get(
	context.Context,
	string,
) (
	record.Record,
	error,
) {
	return record.Record{}, errors.New("a thread of its own was read")
}

func (oneByOne) Summary(
	context.Context,
	string,
) (
	modelledger.Summary,
	error,
) {
	return modelledger.Summary{}, errors.New("a ledger of its own was read")
}

func TestThreadingInSpace_ReadsAllThreadsAtOnce(t *testing.T) {
	reads := oneByOne{madeBy: "git"}
	built := extension.New(extension.Deps{Reader: reads, Folders: rootFolder{}, Ledger: reads})

	got, err := built.InSpace(t.Context(), "s1")

	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, threadview.Info{ID: "t1", SpaceID: "s1", CreatedBy: "git", State: got[0].State}, got[0])
	assert.Equal(t, threadview.Info{ID: "t2", SpaceID: "s1", FolderID: "f2", Asking: true, State: got[1].State}, got[1])
}

func TestThreadingInSpace_ATargetThatCannotBeReadFailsTheWhole(t *testing.T) {
	broken := errors.New("disk")
	built := extension.New(extension.Deps{
		Reader:  madeBy("git"),
		Folders: rootFolder{},
		Ledger:  movingTo("f1"),
		Owned:   unkeyed{err: broken},
	})

	_, err := built.InSpace(t.Context(), "s1")

	require.ErrorIs(t, err, broken)
}
