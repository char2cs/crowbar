package folder

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	folderstore "github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	domainspec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/internal/store"
)

type Upserts struct {
	upserter store.Upserter
}

func NewUpserts(upserter store.Upserter) Upserts {
	return Upserts{upserter: upserter}
}

func (u Upserts) Upsert(
	space string,
	spec record.Spec,
	rev uint64,
) (
	stored folderstore.Stored,
	err error,
) {
	upserted, err := u.upserter.Upsert(hostSpecOf(space, spec), expectedRev(rev))
	if err != nil {
		return folderstore.Stored{}, err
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
	spec record.Spec,
) domainspec.Spec {
	return domainspec.Spec{
		SpaceID: space,
		Key:     spec.Key,
		Parent:  spec.Parent,
		Path:    spec.Path,
		Style: style.Style{
			Icon:      spec.Style.Icon,
			Font:      style.Font(spec.Style.Font),
			Label:     spec.Style.Label,
			Subtext:   spec.Style.Subtext,
			TitleFrom: style.TitleFrom(spec.Style.TitleFrom),
			View:      spec.Style.View,
		},
		State:     domainspec.State{Phase: domainspec.Phase(spec.State.Phase), Detail: spec.State.Detail},
		ForThread: spec.ForThread,
	}
}
