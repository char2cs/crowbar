package spy

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func RichEntry() (
	entry registry.Entry,
) {
	entry = registry.Entry{ID: "rich", Name: "Rich", UIDigest: "d"}
	set := &entry.Contributions
	set.IDETabs = One(set.IDETabs)
	set.IDETabs[0].ID, set.IDETabs[0].Title, set.IDETabs[0].Entry = "t", "T", "e"
	set.Views = One(set.Views)
	set.Views[0].ID, set.Views[0].Entry, set.Views[0].For = "v", "e", "f"
	set.Modals = One(set.Modals)
	set.Modals[0].Params = []string{"p"}
	set.Commands = One(set.Commands)
	set.Commands[0].Opens = &registry.Opens{Modal: "m"}
	set.Actions = One(set.Actions)
	set.Actions[0].Opens = &registry.Opens{NewThread: &registry.NewThreadOpen{Mode: "fresh"}}
	set.Actions[0].Input = &registry.DirectoryInput{Title: "Dir"}
	set.Actions[0].Confirm = &registry.Confirm{Destructive: true}
	set.Settings = []registry.Setting{{
		Key: "rich.on", Section: "S", Title: "On", Description: "d", Type: "boolean", Default: true, Scope: "global",
	}}
	set.SettingsPage = "ui/index.html#settings"
	set.Folders.Owner, set.Folders.Rename, set.Folders.Icon, set.Folders.Remove = true, "git.rename", "git.change-icon", "git.remove"
	set.Folders.IconSources = []registry.IconSource{{ID: "forge", Label: "GitHub", Icon: "star"}}
	return entry
}
