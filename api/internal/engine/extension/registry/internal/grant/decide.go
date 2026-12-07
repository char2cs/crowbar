package grant

import "context"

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
