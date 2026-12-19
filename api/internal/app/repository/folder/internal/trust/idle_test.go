package trust_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/trust"
	"github.com/char2cs/crowbar/api/internal/domain"
)

func TestIdle_OnlyThreadsMarkedWorkingAreWorking(t *testing.T) {
	tests := []struct {
		name   string
		idle   trust.Idle
		thread domain.ThreadID
		want   bool
	}{
		{"nil set", nil, "t1", false},
		{"marked working", trust.Idle{"t1": true}, "t1", true},
		{"other thread", trust.Idle{"t1": true}, "t2", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.idle.IsWorking(tc.thread))
		})
	}
}
