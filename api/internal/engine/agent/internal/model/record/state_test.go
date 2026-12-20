package record_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

func TestStateOfDefaultsAnUnsetStateToReady(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"unset", "", record.StateReady},
		{"pending", record.StatePending, record.StatePending},
		{"running", record.StateRunning, record.StateRunning},
		{"failed", record.StateFailed, record.StateFailed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, record.StateOf(record.Record{State: tc.in}))
		})
	}
}
