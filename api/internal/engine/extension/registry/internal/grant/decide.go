package grant

import (
	"context"
	"fmt"
	"slices"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
)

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
