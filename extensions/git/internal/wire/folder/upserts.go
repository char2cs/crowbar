package folder

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"
)

type Upserts struct {
	upserter Upserter
}

func NewUpserts(upserter Upserter) Upserts {
	return Upserts{upserter: upserter}
}

func (u Upserts) Upsert(
	space string,
	spec folder.Spec,
	rev uint64,
) (
	stored folder.Stored,
	err error,
) {
	upserted, err := u.upserter.Upsert(hostSpecOf(space, spec), expectedRev(rev))
	if err != nil {
		return folder.Stored{}, err
	}
	return storedOf(upserted), nil
}

func expectedRev(rev uint64) *uint64 {
	if rev == 0 {
		return nil
	}
	return &rev
}

func hostSpecOf(
	space string,
	specValue folder.Spec,
) spec.Spec {
	return spec.Spec{
		SpaceID: space,
		Key:     specValue.Key,
		Parent:  specValue.Parent,
		Path:    specValue.Path,
		Style: style.Style{
			Icon:      specValue.Style.Icon,
			Font:      style.Font(specValue.Style.Font),
			Label:     specValue.Style.Label,
			Subtext:   specValue.Style.Subtext,
			TitleFrom: style.TitleFrom(specValue.Style.TitleFrom),
			View:      specValue.Style.View,
		},
		State:     spec.State{Phase: spec.Phase(specValue.State.Phase), Detail: specValue.State.Detail},
		ForThread: specValue.ForThread,
	}
}
