package shell

import (
	"maps"
	"slices"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type Book struct {
	shells map[string]Shell
}

func (b Book) Clone() Book { return Book{shells: maps.Clone(b.shells)} }

func (b Book) Of(id string) (
	Shell,
	bool,
) {
	sh, ok := b.shells[id]
	return sh, ok
}

func (b Book) Live() []string {
	return slices.DeleteFunc(slices.Sorted(maps.Keys(b.shells)), func(id string) bool {
		return !b.shells[id].Live()
	})
}

func (b *Book) Apply(r ledgerrow.Row) {
	body, err := ledgerrow.DecodeBody[Body](r)
	if err != nil {
		return
	}
	known, seen := b.shells[body.ShellID]
	switch {
	case body.Phase == Start && !seen:
		if b.shells == nil {
			b.shells = map[string]Shell{}
		}
		b.shells[body.ShellID] = Shell{TurnID: r.TurnID, Scope: r.Scope}
	case body.Phase == Stopping && seen && known.Live():
		known.Stopping = true
		b.shells[body.ShellID] = known
	case body.Phase == End && seen && known.Live():
		known.Status = body.Status
		b.shells[body.ShellID] = known
	}
}

func (b *Book) Stop(which func(Shell) bool) {
	for id, sh := range b.shells {
		if sh.Live() && which(sh) {
			sh.Status = Stopped
			b.shells[id] = sh
		}
	}
}
