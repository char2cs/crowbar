package operation_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestRetry(t *testing.T) {
	tests := []struct {
		name        string
		space       string
		folder      string
		fake        *fake
		wantCode    problem.Code
		wantErr     error
		wantRetried []string
	}{
		{name: "runs the retry", space: "s", folder: "f", fake: &fake{}, wantRetried: []string{"f"}},
		{name: "empty space", folder: "f", fake: &fake{}, wantCode: problem.InvalidArgument},
		{name: "empty folder", space: "s", fake: &fake{}, wantCode: problem.InvalidArgument},
		{name: "flow error", space: "s", folder: "f", fake: &fake{err: errBoom}, wantErr: errBoom, wantRetried: []string{"f"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, controller, _ := newUsecase(tc.fake)
			err := controller.Retry(context.Background(), tc.space, tc.folder)
			assertOutcome(t, err, tc.wantErr, tc.wantCode)
			assert.Equal(t, tc.wantRetried, tc.fake.retried)
		})
	}
}
