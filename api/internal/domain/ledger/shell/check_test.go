package shell_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/shell"
)

func TestCheck(t *testing.T) {
	cases := []struct {
		name string
		body shell.Body
		ok   bool
	}{
		{"a start", shell.Body{Phase: shell.Start, ShellID: "s"}, true},
		{"a monitor start", shell.Body{Phase: shell.Start, ShellID: "s", Kind: shell.KindMonitor}, true},
		{"a stopping", shell.Body{Phase: shell.Stopping, ShellID: "s"}, true},
		{"a note with a tail", shell.Body{Phase: shell.Note, ShellID: "s", Tail: "line"}, true},
		{"an end with a finishing status", shell.Body{Phase: shell.End, ShellID: "s", Status: shell.Failed}, true},
		{"no id", shell.Body{Phase: shell.Start}, false},
		{"an unknown phase", shell.Body{Phase: "pause", ShellID: "s"}, false},
		{"an end without a status", shell.Body{Phase: shell.End, ShellID: "s"}, false},
		{"an end with an odd status", shell.Body{Phase: shell.End, ShellID: "s", Status: "exploded"}, false},
		{"an odd kind", shell.Body{Phase: shell.Start, ShellID: "s", Kind: "daemon"}, false},
		{"an empty note", shell.Body{Phase: shell.Note, ShellID: "s"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entry, err := row.NewRow(row.KindShell, "T1", "", tc.body)
			require.NoError(t, err)
			assert.Equal(t, tc.ok, shell.Check(entry) == nil)
		})
	}
}
