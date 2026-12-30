package grant

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/signal"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

const factSource = "extension.registry"

type approvalBook struct {
	books   Books
	atomic  store.Atomic[Book, extension.ID]
	emitter signal.Emitter
}

func newApprovals(
	books Books,
	atomic store.Atomic[Book, extension.ID],
	emitter signal.Emitter,
) *approvalBook {
	return &approvalBook{books: books, atomic: atomic, emitter: emitter}
}

func (a *approvalBook) mutate(
	ctx context.Context,
	owner extension.ID,
	change func(book *Book) error,
	facts ...event.Fact,
) error {
	return a.atomic.Atomically(ctx, func(tx store.Tx[Book, extension.ID]) error {
		book, err := tx.FindByKey(ctx, owner)
		if err != nil {
			return fmt.Errorf("grant: find %s: %w", owner, err)
		}
		if book == nil {
			return Unknown{ID: owner.String()}
		}
		if err = change(book); err != nil {
			return err
		}
		if err = tx.Save(ctx, *book); err != nil {
			return fmt.Errorf("grant: save %s: %w", owner, err)
		}
		return a.announce(ctx, tx, owner, facts)
	})
}

func (a *approvalBook) announce(
	ctx context.Context,
	tx store.Tx[Book, extension.ID],
	owner extension.ID,
	facts []event.Fact,
) error {
	for _, fact := range facts {
		fact.ID = uuid.NewString()
		fact.Target = owner.String()
		fact.Source = factSource
		if err := a.emitter.Emit(ctx, tx.Native(), fact); err != nil {
			return fmt.Errorf("grant: announce %s of %s: %w", fact.Name, owner, err)
		}
	}
	return nil
}

func factOf(
	name event.Name,
	payload map[string]string,
) (
	fact event.Fact,
	err error,
) {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return fact, fmt.Errorf("grant: encode %s: %w", name, err)
	}
	return event.Fact{Name: name, Payload: encoded}, nil
}

func changedFact(
	owner extension.ID,
) (
	fact event.Fact,
	err error,
) {
	return factOf(event.ExtensionChanged, map[string]string{"id": owner.String()})
}

func (a *approvalBook) Register(
	ctx context.Context,
	owner extension.ID,
	ask Ask,
) error {
	return a.store(ctx, newBook(owner, ask))
}

func (a *approvalBook) RegisterBundled(
	ctx context.Context,
	owner extension.ID,
	ask Ask,
	decision Decision,
) error {
	book := newBook(owner, ask)
	for index := range book.Grants {
		book.approve(index, decision, BasisInstall)
	}
	return a.store(ctx, book)
}

func (a *approvalBook) Remove(
	ctx context.Context,
	owner extension.ID,
) error {
	return a.atomic.Atomically(ctx, func(tx store.Tx[Book, extension.ID]) error {
		if err := tx.Delete(ctx, owner); err != nil {
			return fmt.Errorf("grant: remove %s: %w", owner, err)
		}
		return nil
	})
}

func (a *approvalBook) store(
	ctx context.Context,
	book Book,
) error {
	return a.atomic.Atomically(ctx, func(tx store.Tx[Book, extension.ID]) error {
		kept, err := tx.FindByKey(ctx, book.Extension)
		if err != nil {
			return fmt.Errorf("grant: register %s: %w", book.Extension, err)
		}
		book.NeverSecrets = book.NeverSecrets && (kept == nil || kept.NeverSecrets)
		if err := tx.Save(ctx, book); err != nil {
			return fmt.Errorf("grant: register %s: %w", book.Extension, err)
		}
		return nil
	})
}

func (a *approvalBook) Pending(
	ctx context.Context,
	owner extension.ID,
	next Ask,
) (
	change Change,
	err error,
) {
	book, err := a.books.FindByKey(ctx, owner)
	if err != nil {
		return change, fmt.Errorf("grant: pending %s: %w", owner, err)
	}
	if book == nil {
		return change, Unknown{ID: owner.String()}
	}
	return Diff(book.Ask, next), nil
}

func (a *approvalBook) List(
	ctx context.Context,
	owner extension.ID,
) (
	grants []Grant,
	err error,
) {
	book, err := a.books.FindByKey(ctx, owner)
	if err != nil {
		return nil, fmt.Errorf("grant: list %s: %w", owner, err)
	}
	if book == nil {
		return nil, nil
	}
	return book.Grants, nil
}

func (a *approvalBook) Approve(
	ctx context.Context,
	id string,
	decision Decision,
) error {
	owner, capability, err := ParseID(id)
	if err != nil {
		return err
	}
	granted, err := factOf(event.PermissionGranted, map[string]string{"extension": owner.String(), "grant": string(capability)})
	if err != nil {
		return err
	}
	return a.decide(ctx, id, Approved, BasisApprove, decision, granted)
}

func (a *approvalBook) Revoke(
	ctx context.Context,
	id string,
	decision Decision,
) error {
	return a.decide(ctx, id, Revoked, "", decision)
}

func (a *approvalBook) decide(
	ctx context.Context,
	id string,
	state State,
	basis Basis,
	decision Decision,
	preceding ...event.Fact,
) error {
	owner, capability, err := ParseID(id)
	if err != nil {
		return err
	}
	changed, err := changedFact(owner)
	if err != nil {
		return err
	}
	return a.mutate(ctx, owner, func(book *Book) error {
		index := book.index(capability)
		if index < 0 {
			return Unknown{ID: id}
		}
		book.Grants[index].State = state
		book.Grants[index].Basis = basis
		book.Grants[index].Decision = decision
		return nil
	}, append(preceding, changed)...)
}

const reasonNotListed = "not in manifest"

func (a *approvalBook) Check(
	ctx context.Context,
	owner extension.ID,
	capability Capability,
) error {
	book, err := a.books.FindByKey(ctx, owner)
	if err != nil {
		return fmt.Errorf("grant: check %s %s: %w", owner, capability, err)
	}
	if book == nil {
		return verdict.Denied{Denial: verdict.Refuse(reasonNotListed)}
	}
	index := book.index(capability)
	if index < 0 {
		return verdict.Denied{Denial: verdict.Refuse(reasonNotListed)}
	}
	if book.Grants[index].State != Approved {
		return verdict.Denied{Denial: verdict.RequireApproval(owner.String(), string(capability))}
	}
	return nil
}

func (a *approvalBook) Hosts(
	ctx context.Context,
	owner extension.ID,
) (
	hosts []string,
	err error,
) {
	book, err := a.books.FindByKey(ctx, owner)
	if err != nil {
		return nil, fmt.Errorf("grant: hosts %s: %w", owner, err)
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

func (a *approvalBook) TurnOn(
	ctx context.Context,
	native any,
	turn Turn,
) (
	restore func(ctx context.Context, native any) error,
	err error,
) {
	changed, err := changedFact(turn.Extension)
	if err != nil {
		return nil, err
	}
	replaced := Book{}
	err = a.within(native).mutate(ctx, turn.Extension, func(book *Book) error {
		replaced = book.clone()
		book.turnOn(turn)
		return nil
	}, changed)
	if err != nil {
		return nil, err
	}
	return a.restoring(replaced, changed), nil
}

func (a *approvalBook) restoring(
	replaced Book,
	changed event.Fact,
) func(
	ctx context.Context,
	native any,
) error {
	return func(
		ctx context.Context,
		native any,
	) error {
		return a.within(native).mutate(ctx, replaced.Extension, func(book *Book) error {
			*book = replaced
			return nil
		}, changed)
	}
}

func (a *approvalBook) within(
	native any,
) *approvalBook {
	joinable, ok := a.atomic.(store.Joinable[Book, extension.ID])
	if !ok || native == nil {
		return a
	}
	return newApprovals(a.books, joinedBooks{books: joinable, native: native}, a.emitter)
}

func (a *approvalBook) Update(
	ctx context.Context,
	owner extension.ID,
	next Ask,
) (
	outcome Verdict,
	err error,
) {
	err = a.mutate(ctx, owner, func(book *Book) error {
		if !Diff(book.Ask, next).Empty() {
			outcome = ReviewRequired
			return nil
		}
		book.Ask = next
		book.retain(next)
		outcome = Applied
		return nil
	})
	return outcome, err
}

func (a *approvalBook) Accept(
	ctx context.Context,
	owner extension.ID,
	next Ask,
	decision Decision,
) error {
	changed, err := changedFact(owner)
	if err != nil {
		return err
	}
	return a.mutate(ctx, owner, func(book *Book) error {
		book.accept(next, decision)
		return nil
	}, changed)
}

func New(
	books Books,
	atomic store.Atomic[Book, extension.ID],
	emitter signal.Emitter,
) Approvals {
	held := newApprovals(books, atomic, emitter)
	return held
}

func AllApproved(
	grants []Grant,
) bool {
	return !slices.ContainsFunc(grants, func(held Grant) bool {
		return held.State != Approved
	})
}

func IsApproved(
	grants []Grant,
	capability Capability,
) bool {
	return slices.ContainsFunc(grants, func(held Grant) bool {
		return held.Capability == capability && held.State == Approved
	})
}
