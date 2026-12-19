package registry

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

const standingFailure = "registry: standing of %s: %w"

type standing struct {
	name        string
	description string
	on          bool
	approved    bool
}

func (r *Registry) standingOf(
	ctx context.Context,
	id extension.ID,
) (
	held standing,
	err error,
) {
	stored, err := r.records.Find(ctx, id)
	if err != nil {
		return held, fmt.Errorf(standingFailure, id, err)
	}
	held.name = id.String()
	if declared, ok := r.lookup(id); ok {
		held.name = declared.offer.Entry.Name
		held.description = declared.offer.Entry.Description
	}
	if stored == nil {
		return held, nil
	}
	grants, err := r.grants.List(ctx, id)
	if err != nil {
		return held, fmt.Errorf(standingFailure, id, err)
	}
	held.on = stored.Desired == record.DesiredEnabled
	held.approved = allApproved(grants)
	return held, nil
}

func allApproved(
	grants []grant.Grant,
) bool {
	for _, held := range grants {
		if held.State != grant.Approved {
			return false
		}
	}
	return true
}
