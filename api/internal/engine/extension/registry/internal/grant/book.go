package grant

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Book struct {
	Extension    extension.ID
	Ask          Ask
	Grants       []Grant
	NeverSecrets bool
}

func (b *Book) index(capability Capability) int {
	return slices.IndexFunc(b.Grants, func(item Grant) bool {
		return item.Capability == capability
	})
}

func (b *Book) retain(next Ask) {
	b.Grants = slices.DeleteFunc(b.Grants, func(item Grant) bool {
		return !slices.Contains(next.Capabilities, item.Capability)
	})
}

func (b *Book) approve(
	index int,
	decision Decision,
	basis Basis,
) {
	b.Grants[index].State = Approved
	b.Grants[index].Basis = basis
	b.Grants[index].Decision = decision
}

func (b *Book) turnOn(turn Turn) {
	reviewed := turn.Decision.Reviewed != ""
	for index, item := range b.Grants {
		waiting := item.State == NeedsApproval && providerReady(item.Capability, turn.Providers)
		seen := reviewed && item.State != Approved
		if waiting || seen {
			b.approve(index, turn.Decision, BasisTurnOn)
		}
	}
}

func (b Book) clone() Book {
	b.Grants = slices.Clone(b.Grants)
	return b
}

func (b *Book) accept(
	next Ask,
	decision Decision,
) {
	for _, capability := range next.Wanted() {
		if b.index(capability) >= 0 {
			continue
		}
		b.Grants = append(b.Grants, Grant{Extension: b.Extension, Capability: capability})
		b.approve(len(b.Grants)-1, decision, BasisReview)
	}
	b.Ask = next
	b.NeverSecrets = b.NeverSecrets && !slices.Contains(next.Capabilities, Secret)
	b.retain(next)
}

func providerReady(
	capability Capability,
	providers []string,
) bool {
	return !capability.NamesInterface() || slices.Contains(providers, capability.Iface())
}

func newBook(
	owner extension.ID,
	ask Ask,
) (book Book) {
	book = Book{Extension: owner, Ask: ask, NeverSecrets: !slices.Contains(ask.Capabilities, Secret)}
	for _, capability := range ask.Wanted() {
		book.Grants = append(book.Grants, Grant{
			Extension:  owner,
			Capability: capability,
			State:      NeedsApproval,
		})
	}
	return book
}

func NeverAskedSecrets(
	ctx context.Context,
	books Books,
	owner extension.ID,
) (
	never bool,
	err error,
) {
	book, err := books.FindByKey(ctx, owner)
	if err != nil {
		return false, fmt.Errorf("grant: secrets of %s: %w", owner, err)
	}
	return book != nil && book.NeverSecrets, nil
}
