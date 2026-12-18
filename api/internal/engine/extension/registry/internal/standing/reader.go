package standing

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/directory"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

const standingFailure = "registry: standing of %s: %w"

type Held struct {
	Name        string
	Description string
	On          bool
	Approved    bool
}

type Records interface {
	Find(
		ctx context.Context,
		id domain.ExtensionID,
	) (
		*record.Record,
		error,
	)
}

type Grants interface {
	List(
		ctx context.Context,
		id domain.ExtensionID,
	) (
		[]grant.Grant,
		error,
	)
}

type Declarations interface {
	Lookup(
		id domain.ExtensionID,
	) (
		directory.Declaration,
		bool,
	)
}

type Reader struct {
	records      Records
	grants       Grants
	declarations Declarations
}

func NewReader(
	records Records,
	grants Grants,
	declarations Declarations,
) *Reader {
	return &Reader{records: records, grants: grants, declarations: declarations}
}

func (r *Reader) Of(
	ctx context.Context,
	id domain.ExtensionID,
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
