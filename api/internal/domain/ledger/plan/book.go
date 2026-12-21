package plan

import (
	"slices"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type Book struct {
	items []Item
}

func (f *Book) Apply(r ledgerrow.Row) {
	if body, err := ledgerrow.DecodeBody[Plan](r); err == nil && r.Scope == "" {
		f.items = Fold(f.items, body)
	}
}

func (f Book) Items() []Item { return slices.Clone(f.items) }

func (f Book) Clone() Book { return Book{items: slices.Clone(f.items)} }
