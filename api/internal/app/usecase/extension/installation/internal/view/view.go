package view

import (
	"github.com/char2cs/crowbar/api/internal/app/model/extensionview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func Of(
	record *registry.Record,
	entry registry.Entry,
) (
	view extensionview.View,
) {
	view = extensionview.View{
		ID:          record.ID.String(),
		Name:        entry.Name,
		Desired:     string(record.Desired),
		State:       string(record.State),
		Reason:      record.Reason,
		Version:     record.Current.Version.String(),
		Digest:      record.Current.Digest,
		InstallID:   record.InstallID,
		Author:      entry.Author,
		Description: entry.Description,
		Bundled:     record.Bundled,
		Adds:        Adds(entry.Contributions),
		Tools:       Tools(entry.Contributions.Tools),
	}
	if record.Staged != nil {
		view.StagedVersion = record.Staged.Version.String()
	}
	return view
}
