package folder

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/failure"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	folderstore "github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	style "github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"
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
	item record.Spec,
	rev uint64,
) (
	stored folderstore.Entry,
	err error,
) {
	upserted, err := u.upserter.Upsert(hostSpecOf(space, item), expectedRev(rev))
	if err != nil {
		return folderstore.Entry{}, named(err)
	}
	return storedOf(upserted), nil
}

func named(err error) error {
	if problem.AsError(err).Kind != problem.KindConflict {
		return err
	}
	return failure.ConflictError{Cause: err}
}

func expectedRev(rev uint64) *uint64 {
	if rev == 0 {
		return nil
	}
	return &rev
}

func hostSpecOf(
	space string,
	item record.Spec,
) spec.Spec {
	return spec.Spec{
		SpaceID: space,
		Key:     item.Key,
		Parent:  item.Parent,
		Path:    item.Path,
		Style: style.Style{
			Icon:      item.Style.Icon,
			Font:      style.Font(item.Style.Font),
			Label:     item.Style.Label,
			Subtext:   item.Style.Subtext,
			TitleFrom: style.TitleFrom(item.Style.TitleFrom),
			View:      item.Style.View,
		},
		State:     spec.State{Phase: spec.Phase(item.State.Phase), Detail: item.State.Detail},
		ForThread: item.ForThread,
	}
}
