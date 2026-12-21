package fake_test

import (
	"testing"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"
)

func TestOperationTableStartsAndIdentifiesOperations(t *testing.T) {
	cases := []struct {
		name     string
		kind     string
		label    string
		wantKind string
	}{
		{name: "import", kind: "import", label: "Importing", wantKind: "import"},
		{name: "merge", kind: "merge", label: "Merging", wantKind: "merge"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			host := fake.NewHost(t.TempDir())
			table := fake.OperationTable(host)
			started := table.Start(tc.kind, tc.label, cm.None[types.FolderKey](), cm.None[string]())
			expect.Equal(t, started.Err() == nil, true)
			expect.Equal(t, table.ID(*started.OK()), host.Operations.Started()[0].ID())
			expect.Equal(t, host.Operations.Started()[0].Kind(), tc.wantKind)
		})
	}
}
