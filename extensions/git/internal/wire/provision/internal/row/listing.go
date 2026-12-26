package row

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	spec "github.com/char2cs/crowbar/extensions/git/internal/provision/spec"
	style "github.com/char2cs/crowbar/extensions/git/internal/provision/style"
)

type Listing struct {
	Listing store.Listing
}

func (l Listing) List(space string) (
	specs []spec.Spec,
	err error,
) {
	stored, err := l.Listing.List(space)
	if err != nil {
		return nil, err
	}
	specs = make([]spec.Spec, 0, len(stored))
	for _, entry := range stored {
		specs = append(specs, specOf(entry.Spec))
	}
	return specs, nil
}

func specOf(item record.Spec) spec.Spec {
	return spec.Spec{
		Key:    item.Key,
		Parent: item.Parent,
		Path:   item.Path,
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
