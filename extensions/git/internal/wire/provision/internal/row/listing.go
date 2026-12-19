package row

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	domainspec "github.com/char2cs/crowbar/extensions/git/internal/provision/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/style"
)

type Listing struct {
	Listing store.Listing
}

func (l Listing) List(space string) (
	specs []domainspec.Spec,
	err error,
) {
	stored, err := l.Listing.List(space)
	if err != nil {
		return nil, err
	}
	specs = make([]domainspec.Spec, 0, len(stored))
	for _, entry := range stored {
		specs = append(specs, specOf(entry.Spec))
	}
	return specs, nil
}

func specOf(spec record.Spec) domainspec.Spec {
	return domainspec.Spec{
		Key:    spec.Key,
		Parent: spec.Parent,
		Path:   spec.Path,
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
