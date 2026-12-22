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
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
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

func (m madeBy) Get(
	_ context.Context,
	id string,
) (
	record.Record,
	error,
) {
	return record.Record{ID: id, CreatedBy: string(m)}, nil
}

type unmoved struct{}

func (unmoved) State(
	context.Context,
	string,
) (
	modelledger.State,
	error,
) {
	return modelledger.State{}, nil
}

type rootFolder struct{}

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
