package extension

import (
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type sourceReads struct {
	source Source
}

func (r sourceReads) Contributions() model.ContributionsView {
	snapshot := r.source.Contributions()
	view := model.ContributionsView{
		Cursor:     snapshot.Revision,
		Extensions: make([]model.ExtensionContributionsView, 0, len(snapshot.Entries)),
	}
	for _, entry := range snapshot.Entries {
		view.Extensions = append(view.Extensions, entryViewOf(entry))
	}
	return view
}

func (r sourceReads) Catalogue() registry.Catalogue {
	return r.source.Catalogue()
}
