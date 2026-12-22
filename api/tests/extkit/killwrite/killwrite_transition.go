package killwrite

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/extkit/crash"
	"github.com/char2cs/crowbar/api/tests/extkit/lifecycle"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/subject"
)

type killwriteTransition struct {
	name  string
	facts []string
	ready func(context.Context, *session.Session, subject.Subject) error
	fire  func(context.Context, *session.Session, subject.Subject) error
}

func transitions(
	subj subject.Subject,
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
		{name: "install", facts: []string{crash.FactExtensionChanged}, ready: lifecycle.Removed, fire: lifecycle.Installed},
		{name: "disable", facts: []string{crash.FactExtensionChanged, crash.FactDecorations}, ready: lifecycle.Ensured, fire: lifecycle.Disabled},
		{
			name:  "uninstall",
			facts: []string{crash.FactExtensionChanged, crash.FactFolderChanged, crash.FactFolderDeleted, crash.FactDecorations},
			ready: lifecycle.Ensured,
			fire:  lifecycle.Uninstalled,
		},
		{name: "update", facts: []string{crash.FactExtensionChanged}, ready: lifecycle.Ensured, fire: lifecycle.Updated},
		{name: "migrate", facts: []string{crash.FactExtensionChanged}, ready: lifecycle.Ensured, fire: lifecycle.Migrated},
	}, nil
}
