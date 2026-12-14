package extension

import (
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func (u *usecase) viewOf(
	record *registry.Record,
) (
	view model.ExtensionView,
) {
	entry, _ := u.records.Entry(record.ID)
	view = model.ExtensionView{
		ID:        record.ID.String(),
		Desired:   string(record.Desired),
		State:     string(record.State),
		Reason:    record.Reason,
		Version:   record.Current.Version.String(),
		Digest:    record.Current.Digest,
		InstallID: record.InstallID,
		Author:    entry.Author,
		Adds:      addsOf(entry.Contributions),
		Tools:     toolsOf(entry.Contributions.Tools),
	}
	if record.Staged != nil {
		view.StagedVersion = record.Staged.Version.String()
	}
	return view
}
