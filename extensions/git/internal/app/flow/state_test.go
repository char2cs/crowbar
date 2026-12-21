package flow_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app/flow"
)

type newStateBuildsTheFolderServicesCase struct {
	name  string
	bound bool
}

func (tc newStateBuildsTheFolderServicesCase) run(t *testing.T) {
	if !tc.bound {
		t.Fatalf("%s service is not built", tc.name)
	}
}

func TestNewStateBuildsTheFolderServices(t *testing.T) {
	s := newStack(t)
	state := flow.NewState(s.ports, s.core)
	tests := []newStateBuildsTheFolderServicesCase{
		{name: "lock", bound: state.Lock != nil},
		{name: "folder", bound: state.Folder != nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
