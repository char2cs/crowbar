package operation_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	repooperation "github.com/char2cs/crowbar/api/internal/app/repository/operation"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestDismiss(t *testing.T) {
	tests := []struct {
		name     string
		id       string
		fake     *fake
		wantCode problem.Code
		wantErr  error
		wantIDs  []string
	}{
		{name: "dismisses", id: "op-1", fake: &fake{}, wantIDs: []string{"op-1"}},
		{name: "empty id", id: "", fake: &fake{}, wantCode: problem.InvalidArgument},
		{name: "repository error", id: "op-1", fake: &fake{err: errBoom}, wantErr: errBoom, wantIDs: []string{"op-1"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, _, dismisser := newUsecase(tc.fake)
			_, err := dismisser.Dismiss(context.Background(), tc.id)
			assertOutcome(t, err, tc.wantErr, tc.wantCode)
			assert.Equal(t, tc.wantIDs, tc.fake.dismissed)
		})
	}
}

func TestDismissFailed(t *testing.T) {
	subject := repooperation.Subject{Space: "s", Folder: "f"}
	tests := []struct {
		name     string
		kind     domainoperation.Kind
		fake     *fake
		wantCode problem.Code
		wantErr  error
		wantSubj []repooperation.Subject
	}{
		{name: "dismisses", kind: domainoperation.ThreadCreate, fake: &fake{}, wantSubj: []repooperation.Subject{subject}},
		{name: "empty kind", fake: &fake{}, wantCode: problem.InvalidArgument},
		{
			name: "repository error", kind: domainoperation.ThreadCreate, fake: &fake{err: errBoom},
			wantErr: errBoom, wantSubj: []repooperation.Subject{subject},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, _, dismisser := newUsecase(tc.fake)
			err := dismisser.DismissFailed(context.Background(), tc.kind, subject)
			assertOutcome(t, err, tc.wantErr, tc.wantCode)
			assert.Equal(t, tc.wantSubj, tc.fake.failed)
		})
	}
}
