package flow_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app/flow"
)

func TestNewStateBuildsTheFolderServices(t *testing.T) {
	s := newStack(t)
	state := flow.NewState(s.ports, s.core)
	tests := []struct {
		name  string
		bound bool
	}{
		{name: "lock", bound: state.Lock != nil},
		{name: "folder", bound: state.Folder != nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if !tc.bound {
				t.Fatalf("%s service is not built", tc.name)
			}
		})
	}
}
