package removal_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/removal"
)

func TestDeleteFolderRefusesWhileAThreadWorks(t *testing.T) {
	tests := []deleteCase{
		{name: "thread directly inside", target: "home", states: map[string]string{"a": "running"}, wantErr: removal.ErrSubtreeWorking},
		{name: "sub-thread", target: "home", states: map[string]string{"a": "ready", "c": "running"}, wantErr: removal.ErrSubtreeWorking},
		{name: "thread in a nested folder", target: "home", states: map[string]string{"b": "running"}, wantErr: removal.ErrSubtreeWorking},
		{name: "refusal deletes no pending thread", target: "home", states: map[string]string{"a": "pending", "b": "running"}, wantErr: removal.ErrSubtreeWorking},
		{name: "state read failure", target: "home", stateErr: errBoom, wantErr: errBoom},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { runDeleteCase(t, tt) })
	}
}
