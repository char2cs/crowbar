package removal_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/removal"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const named = "3b241101-e2bb-4255-8caf-4136c566a962"

type deleteRecord struct {
	startErr  error
	settleErr error
	started   []fact.Spec
	finished  []string
	refused   []error
}

func (r *deleteRecord) Start(
	_ context.Context,
	spec fact.Spec,
) (
	domainoperation.Operation,
	error,
) {
	r.started = append(r.started, spec)
	return domainoperation.Operation{ID: spec.ID}, r.startErr
}

func (r *deleteRecord) Finish(
	_ context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	r.finished = append(r.finished, id)
	return domainoperation.Operation{}, r.settleErr
}

func (r *deleteRecord) Refuse(
	_ context.Context,
	_ string,
	cause error,
) (
	domainoperation.Operation,
	error,
) {
	r.refused = append(r.refused, cause)
	return domainoperation.Operation{}, r.settleErr
}

type recordCase struct {
	name         string
	operation    string
	record       deleteRecord
	failure      error
	wantErr      error
	wantStarted  int
	wantFinished []string
	wantRefused  bool
	wantKept     bool
}

func recordCases() []recordCase {
	settled := deleteRecord{settleErr: problem.ErrConflict}
	return []recordCase{
		{name: "a removal without a name keeps no record"},
		{name: "a done one is finished", operation: named, wantStarted: 1, wantFinished: []string{named}},
		{name: "a failed one says why", operation: named, failure: errBoom, wantErr: errBoom, wantStarted: 1, wantRefused: true},
		{name: "one that cannot be recorded does not begin", operation: named, record: deleteRecord{startErr: errBoom}, wantErr: errBoom, wantStarted: 1, wantKept: true},
		{name: "one settled with its row is done", operation: named, record: settled, wantStarted: 1, wantFinished: []string{named}},
		{name: "one settled with its row still fails for its reason", operation: named, record: settled, failure: errBoom, wantErr: errBoom, wantStarted: 1, wantRefused: true},
		{name: "a record that cannot be finished is told", operation: named, record: deleteRecord{settleErr: errBoom}, wantErr: errBoom, wantStarted: 1, wantFinished: []string{named}},
	}
}

func (c recordCase) check(
	t *testing.T,
	record *deleteRecord,
	err error,
) {
	t.Helper()
	require.ErrorIs(t, err, c.wantErr)
	assert.Len(t, record.started, c.wantStarted)
	assert.Equal(t, c.wantFinished, record.finished)
	assert.Equal(t, c.wantRefused, len(record.refused) == 1 && errors.Is(record.refused[0], errBoom))
}

func TestDeleteThread_KeepsTheRecordItsRequestNames(t *testing.T) {
	for _, tt := range recordCases() {
		t.Run(tt.name, func(t *testing.T) {
			record := tt.record
			threads := &deleteThreads{deleteErr: tt.failure}

			_, err := removal.New(&deleteFolders{}, threads, threads, &record, &record).
				Thread(t.Context(), request.Delete{Space: spaceID, ID: "t1", Operation: tt.operation})

			tt.check(t, &record, err)
			assert.Equal(t, tt.wantKept, len(threads.deleted) == 0)
		})
	}
}

func TestDeleteFolder_KeepsTheRecordItsRequestNames(t *testing.T) {
	for _, tt := range recordCases() {
		t.Run(tt.name, func(t *testing.T) {
			record := tt.record
			folders := &deleteFolders{snapshot: folder.Snapshot{Tree: deleteTree()}, deleteErr: tt.failure}

			err := removal.New(folders, &deleteThreads{}, &deleteThreads{}, &record, &record).
				Folder(t.Context(), request.Delete{Space: spaceID, ID: "home", Operation: tt.operation})

			tt.check(t, &record, err)
			assert.Equal(t, tt.wantKept, len(folders.deleted) == 0)
		})
	}
}

func TestDelete_RecordsWhatIsRemovedUnderTheNameOfTheRequest(t *testing.T) {
	record := &deleteRecord{}
	folders := &deleteFolders{snapshot: folder.Snapshot{Tree: deleteTree()}}
	deleter := removal.New(folders, &deleteThreads{}, &deleteThreads{}, record, record)

	require.NoError(t, deleter.Folder(t.Context(), request.Delete{Space: spaceID, ID: "home", Operation: named}))
	_, err := deleter.Thread(t.Context(), request.Delete{Space: spaceID, ID: "t1", Operation: named})

	require.NoError(t, err)
	assert.Equal(t, []fact.Spec{
		{ID: named, Kind: removal.FolderDeleteKind, Label: "Delete folder", Subject: fact.Subject{Space: spaceID, Folder: "home"}, Origin: event.UserOrigin()},
		{ID: named, Kind: removal.ThreadDeleteKind, Label: "Delete thread", Subject: fact.Subject{Space: spaceID, Thread: "t1"}, Origin: event.UserOrigin()},
	}, record.started)
}

func TestDelete_ARemovalTheShutdownCutsIsLeftForTheNextStart(t *testing.T) {
	ctx, shut := context.WithCancel(t.Context())
	shut()
	record := &deleteRecord{}
	threads := &deleteThreads{deleteErr: errBoom}

	_, err := removal.New(&deleteFolders{}, threads, threads, record, record).
		Thread(ctx, request.Delete{Space: spaceID, ID: "t1", Operation: named})

	require.ErrorIs(t, err, errBoom)
	assert.Empty(t, record.refused)
}
