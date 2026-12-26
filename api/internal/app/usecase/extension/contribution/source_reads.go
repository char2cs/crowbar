package contribution

import (
	"github.com/char2cs/crowbar/api/internal/app/model/contributioncatalog"
	"github.com/char2cs/crowbar/api/internal/app/model/extensionview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type sourceReads struct {
	source     Source
	catalogues Catalogues
}

func (r sourceReads) Contributions() (
	view contributioncatalog.Catalog,
) {
	snapshot := r.source.Contributions()
	view = contributioncatalog.Catalog{
		Cursor:     snapshot.Revision,
		Extensions: make([]contributioncatalog.Extension, 0, len(snapshot.Entries)),
	}
	for _, entry := range snapshot.Entries {
		view.Extensions = append(view.Extensions, entryViewOf(entry))
	}
	return view
}

func (r sourceReads) Catalogue() registry.Catalogue {
	return r.catalogues.Catalogue()
}

func (r sourceReads) SafeMode() (
	view extensionview.SafeModeView,
) {
	held := r.source.SafeMode()
	view = extensionview.SafeModeView{Active: held.Active, Blamed: make([]string, 0, len(held.Blamed))}
	for _, id := range held.Blamed {
		view.Blamed = append(view.Blamed, id.String())
	}
	return view
}

func New(
	source Source,
	catalogues Catalogues,
) Reader {
	return sourceReads{source: source, catalogues: catalogues}
}
