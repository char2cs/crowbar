package profile

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

const standingFailure = "registry: standing of %s: %w"

type heldReader struct {
	registrations registrations
}

func NewReader(
	held registrations,
) Reader {
	return &heldReader{registrations: held}
}

func (r *heldReader) Of(
	ctx context.Context,
	id extension.ID,
) (
	held Held,
	err error,
) {
	stored, err := r.registrations.Find(ctx, id)
	if err != nil {
		return held, fmt.Errorf(standingFailure, id, err)
	}
	held.Name = id.String()
	if declared, ok := r.registrations.Lookup(id); ok {
		held.Name = declared.Offer.Entry.Name
		held.Description = declared.Offer.Entry.Description
	}
	if stored == nil {
		return held, nil
	}
	grants, err := r.registrations.ListGrants(ctx, id)
	if err != nil {
		return held, fmt.Errorf(standingFailure, id, err)
	}
	held.On = stored.Desired == record.DesiredEnabled
	held.Approved = grant.AllApproved(grants)
	held.MCP = grant.IsApproved(grants, grant.MCP)
	return held, nil
}
