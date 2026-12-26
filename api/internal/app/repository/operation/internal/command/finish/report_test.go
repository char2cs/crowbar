package finish_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/dismiss"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/finish"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const reportID = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d501"

type reportCase struct {
	name      string
	id        string
	cancelled bool
	wantCode  problem.Code
	wantText  string
}

func TestReport(t *testing.T) {
	t.Parallel()

	tests := []reportCase{
		{name: "stores the progress", id: reportID, wantText: "cloning"},
		{name: "a cancelled operation conflicts", id: reportID, cancelled: true, wantCode: problem.Conflict},
		{name: "unknown operation", id: OtherID, wantCode: problem.NotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c reportCase) check(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	ops, _ := NewOps(t)
	clock := NewClock()
	MustStart(t, ops, clock, SpecOf(reportID))
	if c.cancelled {
		_, err := dismiss.Cancel(ctx, ops, clock, reportID)
		require.NoError(t, err)
	}

	err := finish.Report(ctx, ops, clock, c.id, domainoperation.Progress{Text: "cloning"})

	assert.Equal(t, c.wantCode, CodeOf(err))
	assert.Equal(t, c.wantText, MustFind(t, ops, reportID).Progress.Text)
}
