package shell

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func Check(r row.Row) error {
	return row.CheckNamed(r, named)
}

func named(b Body) bool {
	if b.ShellID == "" || !knownKind(b.Kind) {
		return false
	}
	return b.Phase == Start || b.Phase == Stopping || b.Phase == Note && b.Tail != "" ||
		b.Phase == End && StatusEnds(b.Status)
}

func knownKind(kind string) bool {
	return kind == "" || kind == KindShell || kind == KindMonitor
}
