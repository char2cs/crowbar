package port_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app/double/world"
	"github.com/char2cs/crowbar/extensions/git/internal/app/port"
)

type newBindsEveryHostImportCase struct {
	name  string
	bound bool
}

func (tc newBindsEveryHostImportCase) run(t *testing.T) {
	if !tc.bound {
		t.Fatalf("%s port is not bound", tc.name)
	}
}

func TestNewBindsEveryHostImport(t *testing.T) {
	w := world.New(t)
	ports := port.New(world.ImportsOver(w.Host, w.Repo))
	tests := []newBindsEveryHostImportCase{
		{name: "folders", bound: ports.FolderReader != nil},
		{name: "spaces", bound: ports.Spaces != nil},
		{name: "threads", bound: ports.ThreadReader != nil},
		{name: "operations", bound: ports.Operations != nil},
		{name: "names", bound: ports.Names != nil},
		{name: "handoff", bound: ports.Handoff != nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
