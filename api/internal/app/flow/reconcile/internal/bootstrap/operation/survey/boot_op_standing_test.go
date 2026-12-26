package survey_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/bootstrap/operation/survey"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type refusalCase struct {
	name     string
	standing extension.BootOpStanding
	want     *problem.Error
}

func (c refusalCase) check(
	t *testing.T,
) {
	err := survey.Refusal(c.standing)

	if c.want == nil {
		require.NoError(t, err)
		return
	}
	require.Equal(t, problem.Of(c.want), problem.Of(err))
}

func TestRefusal(t *testing.T) {
	off := &problem.Error{Code: problem.FailedDependency, Message: "Git is off", Data: map[string]any{problem.ExtensionDataKey: "git"}}
	unapproved := &problem.Error{Code: problem.NeedsApproval, Message: "Git needs approval in Settings › Extensions", Data: map[string]any{problem.ExtensionDataKey: "git"}}
	tests := []refusalCase{
		{name: "an approved extension that is on", standing: extension.BootOpStanding{ID: "git", Name: "Git", On: true, Approved: true}},
		{name: "an extension that is off", standing: extension.BootOpStanding{ID: "git", Name: "Git", Approved: true}, want: off},
		{name: "an unapproved extension", standing: extension.BootOpStanding{ID: "git", Name: "Git", On: true}, want: unapproved},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}
