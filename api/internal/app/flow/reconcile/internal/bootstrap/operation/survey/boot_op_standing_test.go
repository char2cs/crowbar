package survey_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/bootstrap/operation/survey"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func assertRefusal(
	t *testing.T,
	err error,
	code problem.Code,
	message string,
) {
	t.Helper()
	if message == "" {
		require.NoError(t, err)
		return
	}
	assert.Equal(t, code, problem.CodeOf(err))
	assert.ErrorContains(t, err, message)
}

func TestRefusal(t *testing.T) {
	tests := []struct {
		name     string
		standing extension.BootOpStanding
		wantCode problem.Code
		want     string
	}{
		{name: "an approved extension that is on", standing: extension.BootOpStanding{Name: "Git", On: true, Approved: true}},
		{name: "an extension that is off", standing: extension.BootOpStanding{Name: "Git", Approved: true}, wantCode: problem.FailedDependency, want: "Git is off"},
		{name: "an unapproved extension", standing: extension.BootOpStanding{Name: "Git", On: true}, wantCode: problem.Forbidden, want: "Git needs approval in Settings › Extensions"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertRefusal(t, survey.Refusal(tc.standing), tc.wantCode, tc.want)
		})
	}
}
