package reading_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	"github.com/char2cs/crowbar/api/internal/app/usecase/operation/reading"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var errBoom = errors.New("boom")

type fake struct {
	ops []domainoperation.Operation
	err error
}

func (f *fake) Get(
	_ context.Context,
	id string,
) (
	*domainoperation.Operation,
	error,
) {
	if f.err != nil {
		return nil, f.err
	}
	for i := range f.ops {
		if f.ops[i].ID == id {
			return &f.ops[i], nil
		}
	}
	return nil, nil
}

func (f *fake) Snapshot(
	_ context.Context,
) (
	[]domainoperation.Operation,
	error,
) {
	return append([]domainoperation.Operation(nil), f.ops...), f.err
}

func (f *fake) Open(
	_ context.Context,
	_ domainoperation.Kind,
	_ string,
) (
	[]domainoperation.Operation,
	error,
) {
	return nil, f.err
}

func (f *fake) OpenOfThread(
	_ context.Context,
	_ string,
) (
	[]domainoperation.Operation,
	error,
) {
	return nil, f.err
}

func (f *fake) CountExpired(
	_ context.Context,
	_ time.Time,
) (
	int,
	error,
) {
	return 0, f.err
}

func assertOutcome(
	t *testing.T,
	err error,
	wantErr error,
	wantCode problem.Code,
) {
	t.Helper()
	if wantErr != nil {
		require.ErrorIs(t, err, wantErr)
		return
	}
	if wantCode != "" {
		assert.Equal(t, wantCode, problem.CodeOf(err))
		return
	}
	require.NoError(t, err)
}

func TestList(t *testing.T) {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name    string
		fake    *fake
		want    []string
		wantErr error
	}{
		{
			name: "oldest update first",
			fake: &fake{ops: []domainoperation.Operation{
				{ID: "b", UpdatedAt: base.Add(time.Minute)},
				{ID: "a", UpdatedAt: base},
				{ID: "c", UpdatedAt: base.Add(2 * time.Minute)},
			}},
			want: []string{"a", "b", "c"},
		},
		{name: "empty", fake: &fake{}},
		{name: "repository error", fake: &fake{err: errBoom}, wantErr: errBoom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			reader := reading.New(tc.fake)
			got, err := reader.List(context.Background())
			assertOutcome(t, err, tc.wantErr, "")
			assert.Equal(t, tc.want, idsOf(got))
		})
	}
}

func idsOf(
	ops []domainoperation.Operation,
) (
	ids []string,
) {
	for _, op := range ops {
		ids = append(ids, op.ID)
	}
	return ids
}

const replayKey = "0b6f3f0e-5f5e-4a3e-9a4e-1d1e6f1a2b3c"

func TestReplay(t *testing.T) {
	subject := fact.Subject{Space: "s", Folder: "f"}
	stored := domainoperation.Operation{ID: replayKey, Kind: domainoperation.ThreadCreate, Space: "s", Folder: "f"}
	tests := []struct {
		name      string
		key       string
		subject   fact.Subject
		fake      *fake
		wantFound bool
		wantCode  problem.Code
		wantErr   error
	}{
		{name: "no key", fake: &fake{}},
		{name: "unknown key", key: replayKey, subject: subject, fake: &fake{}},
		{name: "known key", key: replayKey, subject: subject, fake: &fake{ops: []domainoperation.Operation{stored}}, wantFound: true},
		{name: "not a uuid", key: "nope", subject: subject, fake: &fake{}, wantCode: problem.InvalidArgument},
		{
			name: "other subject", key: replayKey, subject: fact.Subject{Space: "s", Folder: "g"},
			fake: &fake{ops: []domainoperation.Operation{stored}}, wantCode: problem.OperationIDConflict,
		},
		{name: "repository error", key: replayKey, subject: subject, fake: &fake{err: errBoom}, wantErr: errBoom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			reader := reading.New(tc.fake)
			op, found, err := reader.Replay(context.Background(), tc.key, domainoperation.ThreadCreate, tc.subject)
			assertOutcome(t, err, tc.wantErr, tc.wantCode)
			assert.Equal(t, tc.wantFound, found)
			assert.Equal(t, tc.wantFound, op.ID == replayKey)
		})
	}
}
