package operation_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	repooperation "github.com/char2cs/crowbar/api/internal/app/repository/operation"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const replayKey = "0b6f3f0e-5f5e-4a3e-9a4e-1d1e6f1a2b3c"

func TestReplay(t *testing.T) {
	subject := repooperation.Subject{Space: "s", Folder: "f"}
	stored := domainoperation.Operation{ID: replayKey, Kind: domainoperation.ThreadCreate, Space: "s", Folder: "f"}
	tests := []struct {
		name      string
		key       string
		subject   repooperation.Subject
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
			name: "other subject", key: replayKey, subject: repooperation.Subject{Space: "s", Folder: "g"},
			fake: &fake{ops: []domainoperation.Operation{stored}}, wantCode: problem.OperationIDConflict,
		},
		{name: "repository error", key: replayKey, subject: subject, fake: &fake{err: errBoom}, wantErr: errBoom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			reader, _, _ := newUsecase(tc.fake)
			op, found, err := reader.Replay(context.Background(), tc.key, domainoperation.ThreadCreate, tc.subject)
			assertOutcome(t, err, tc.wantErr, tc.wantCode)
			assert.Equal(t, tc.wantFound, found)
			assert.Equal(t, tc.wantFound, op.ID == replayKey)
		})
	}
}
