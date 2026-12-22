package killwrite

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/extkit/fault"
	"github.com/char2cs/crowbar/api/tests/extkit/install"
	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
)

type killwriteTransition struct {
	name  string
	facts []string
	ready func(context.Context, *session.Session, manifest.Subject) error
	fire  func(context.Context, *session.Session, manifest.Subject) error
}

func transitions(
	subj manifest.Subject,
) (
	steps []killwriteTransition,
	err error,
) {
	if subj.Update == "" {
		return nil, ErrNoUpdate
	}
	if subj.Migrate == "" {
		return nil, ErrNoMigrate
	}
	return []killwriteTransition{
		{name: "install", facts: []string{fault.FactExtensionChanged}, ready: install.Removed, fire: install.Installed},
		{name: "disable", facts: []string{fault.FactExtensionChanged, fault.FactDecorations}, ready: install.Ensured, fire: install.Disabled},
		{
			name:  "uninstall",
			facts: []string{fault.FactExtensionChanged, fault.FactFolderChanged, fault.FactFolderDeleted, fault.FactDecorations},
			ready: install.Ensured,
			fire:  install.Uninstalled,
		},
		{name: "update", facts: []string{fault.FactExtensionChanged}, ready: install.Ensured, fire: install.Updated},
		{name: "migrate", facts: []string{fault.FactExtensionChanged}, ready: install.Ensured, fire: install.Migrated},
	}, nil
}
