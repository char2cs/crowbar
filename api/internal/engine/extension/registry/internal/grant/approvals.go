package grant

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

type Approvals struct {
	books  Books
	atomic store.Atomic[Book, domainextension.ID]
}

func New(
	books Books,
	atomic store.Atomic[Book, domainextension.ID],
) *Approvals {
	return &Approvals{books: books, atomic: atomic}
}

func (a *Approvals) mutate(
	ctx context.Context,
	extension domainextension.ID,
	change func(book *Book) error,
) error {
	return a.atomic.Atomically(ctx, func(tx store.Tx[Book, domainextension.ID]) error {
		book, err := tx.FindByKey(ctx, extension)
		if err != nil {
			return fmt.Errorf("grant: find %s: %w", extension, err)
		}
		if book == nil {
			return Unknown{ID: extension.String()}
		}
		if err = change(book); err != nil {
			return err
		}
		if err = tx.Save(ctx, *book); err != nil {
			return fmt.Errorf("grant: save %s: %w", extension, err)
		}
		return nil
	})
}

func (a *Approvals) Register(
	ctx context.Context,
	extension domainextension.ID,
	ask Ask,
) error {
	return a.store(ctx, newBook(extension, ask))
}

func (a *Approvals) RegisterBundled(
	ctx context.Context,
	extension domainextension.ID,
	ask Ask,
	decision Decision,
) error {
	book := newBook(extension, ask)
	for index := range book.Grants {
		book.approve(index, decision, BasisInstall)
	}
	return a.store(ctx, book)
}

func (a *Approvals) Remove(
	ctx context.Context,
	extension domainextension.ID,
) error {
	return a.atomic.Atomically(ctx, func(tx store.Tx[Book, domainextension.ID]) error {
		if err := tx.Delete(ctx, extension); err != nil {
			return fmt.Errorf("grant: remove %s: %w", extension, err)
		}
		return nil
	})
}

func (a *Approvals) store(
	ctx context.Context,
	book Book,
) error {
	return a.atomic.Atomically(ctx, func(tx store.Tx[Book, domainextension.ID]) error {
		if err := tx.Save(ctx, book); err != nil {
			return fmt.Errorf("grant: register %s: %w", book.Extension, err)
		}
		return nil
	})
}

func (a *Approvals) Owner(
	id string,
) (
	extension domainextension.ID,
	err error,
) {
	extension, _, err = ParseID(id)
	return extension, err
}

func (a *Approvals) List(
	ctx context.Context,
	extension domainextension.ID,
) (
	grants []Grant,
	err error,
) {
	book, err := a.books.FindByKey(ctx, extension)
	if err != nil {
		return nil, fmt.Errorf("grant: list %s: %w", extension, err)
	}
	if book == nil {
		return nil, nil
	}
	return book.Grants, nil
}

func (a *Approvals) Approve(
	ctx context.Context,
	id string,
	decision Decision,
) error {
	return a.decide(ctx, id, Approved, BasisApprove, decision)
}

func (a *Approvals) Revoke(
	ctx context.Context,
	id string,
	decision Decision,
) error {
	return a.decide(ctx, id, Revoked, "", decision)
}

func (a *Approvals) decide(
	ctx context.Context,
	id string,
	state State,
	basis Basis,
	decision Decision,
) error {
	extension, capability, err := ParseID(id)
	if err != nil {
		return err
	}
	return a.mutate(ctx, extension, func(book *Book) error {
		index := book.index(capability)
		if index < 0 {
			return Unknown{ID: id}
		}
		book.Grants[index].State = state
		book.Grants[index].Basis = basis
		book.Grants[index].Decision = decision
		return nil
	})
}

const reasonNotListed = "not in manifest"

func (a *Approvals) Check(
	ctx context.Context,
	extension domainextension.ID,
	capability Capability,
) error {
	book, err := a.books.FindByKey(ctx, extension)
	if err != nil {
		return fmt.Errorf("grant: check %s %s: %w", extension, capability, err)
	}
	if book == nil {
		return verdict.Denied{Denial: verdict.Refused{Reason: reasonNotListed}}
	}
	index := book.index(capability)
	if index < 0 {
		return verdict.Denied{Denial: verdict.Refused{Reason: reasonNotListed}}
	}
	if book.Grants[index].State != Approved {
		return verdict.Denied{Denial: verdict.NeedsApproval{Grant: string(capability)}}
	}
	return nil
}

func (a *Approvals) Hosts(
	ctx context.Context,
	extension domainextension.ID,
) (
	hosts []string,
	err error,
) {
	book, err := a.books.FindByKey(ctx, extension)
	if err != nil {
		return nil, fmt.Errorf("grant: hosts %s: %w", extension, err)
	}
	if book == nil {
		return nil, nil
	}
	for _, item := range book.Grants {
		if item.State == Approved && item.Capability.IsNet() {
			hosts = append(hosts, item.Capability.Host())
		}
	}
	slices.Sort(hosts)
	return hosts, nil
}

func (a *Approvals) TurnOn(
	ctx context.Context,
	turn Turn,
) error {
	return a.mutate(ctx, turn.Extension, func(book *Book) error {
		book.turnOn(turn)
		return nil
	})
}

func (a *Approvals) Update(
	ctx context.Context,
	extension extension.ID,
	next Ask,
) (
	verdict Verdict,
	err error,
) {
	err = a.mutate(ctx, extension, func(book *Book) error {
		if !Diff(book.Ask, next).Empty() {
			verdict = ReviewRequired
			return nil
		}
		book.Ask = next
		book.retain(next)
		verdict = Applied
		return nil
	})
	return verdict, err
}

func (a *Approvals) Accept(
	ctx context.Context,
	extension extension.ID,
	next Ask,
	decision Decision,
) error {
	return a.mutate(ctx, extension, func(book *Book) error {
		book.accept(next, decision)
		return nil
	})
}
