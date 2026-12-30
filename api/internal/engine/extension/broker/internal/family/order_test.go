package family

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/identity"
)

const (
	leaderPID = 100
	started   = "5"
)

func member(
	pid int,
	parent int,
) row {
	return row{pid: pid, parent: parent, session: leaderPID, start: started}
}

func numbers(
	rows []row,
) (
	pids []int,
) {
	for _, each := range rows {
		pids = append(pids, each.pid)
	}
	return pids
}

func TestParentsFirst_TheLeaderIsAskedBeforeItsDescendants(t *testing.T) {
	tests := []struct {
		name  string
		table []row
		want  []int
	}{
		{"a child listed before the leader", []row{member(101, leaderPID), member(leaderPID, 1)}, []int{100, 101}},
		{
			"three generations listed backwards",
			[]row{member(103, 102), member(102, 101), member(101, leaderPID), member(leaderPID, 1)},
			[]int{100, 101, 102, 103},
		},
		{
			"one whose parent ended, listed first",
			[]row{member(90, 1), member(101, leaderPID), member(leaderPID, 1)},
			[]int{100, 90, 101},
		},
		{"a leader that is gone", []row{member(102, 101), member(101, 1)}, []int{101, 102}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			leader := identity.Process{Group: leaderPID, Start: started}

			assert.Equal(t, tt.want, numbers(related(tt.table, leader, nil)))
		})
	}
}
