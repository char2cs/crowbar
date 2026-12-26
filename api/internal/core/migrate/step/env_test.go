package step_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
)

func TestEnvReport_TellsWhoeverListensAndIsSafeWithNoListener(t *testing.T) {
	told := []string{}
	step.Env{Told: func(detail string) { told = append(told, detail) }}.Report("half way")
	step.Env{}.Report("unheard")

	assert.Equal(t, []string{"half way"}, told)
}
