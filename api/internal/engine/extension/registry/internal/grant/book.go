package grant

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Book struct {
	Extension domain.ExtensionID
	Ask       Ask
	Grants    []Grant
}

type Turn struct {
	Extension domain.ExtensionID
	Decision  Decision
	Providers []string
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
	for index, item := range b.Grants {
		if item.State == NeedsApproval && providerReady(item.Capability, turn.Providers) {
			b.approve(index, turn.Decision, BasisTurnOn)
		}
	}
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
	b.retain(next)
}

func providerReady(
	capability Capability,
	providers []string,
) bool {
	return !capability.IsUse() || slices.Contains(providers, capability.Iface())
}

func newBook(
	extension domain.ExtensionID,
	ask Ask,
) (book Book) {
	book = Book{Extension: extension, Ask: ask}
	for _, capability := range ask.Wanted() {
		book.Grants = append(book.Grants, Grant{
			Extension:  extension,
			Capability: capability,
			State:      NeedsApproval,
		})
	}
	return book
}
