package plan

import (
	"slices"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type Book struct {
	items []Item
}

func (b *Book) Apply(r ledgerrow.Row) {
	if body, err := ledgerrow.DecodeBody[Plan](r); err == nil && r.Scope == "" {
		b.items = Fold(b.items, body)
	}
}

func (b Book) Items() []Item { return slices.Clone(b.items) }

func (b Book) Clone() Book { return Book{items: slices.Clone(b.items)} }
