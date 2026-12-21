package standing

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/standing/internal/source"
)

const standingFailure = "registry: standing of %s: %w"

type standingReader struct {
	records      source.Records
	grants       source.Grants
	declarations source.Declarations
}

func NewReader(
	records source.Records,
	grants source.Grants,
	declarations source.Declarations,
) Reader {
	return &standingReader{records: records, grants: grants, declarations: declarations}
}

func (r *standingReader) Of(
	ctx context.Context,
	id extension.ID,
) (
	held Held,
	err error,
) {
	stored, err := r.records.Find(ctx, id)
	if err != nil {
		return held, fmt.Errorf(standingFailure, id, err)
	}
	held.Name = id.String()
	if declared, ok := r.declarations.Lookup(id); ok {
		held.Name = declared.Offer.Entry.Name
		held.Description = declared.Offer.Entry.Description
	}
	if stored == nil {
		return held, nil
	}
	grants, err := r.grants.List(ctx, id)
	if err != nil {
		return held, fmt.Errorf(standingFailure, id, err)
	}
	held.On = stored.Desired == record.DesiredEnabled
	held.Approved = allApproved(grants)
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
