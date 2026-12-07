package manifest_test

import (
	"testing"
)

func TestValidateReferences(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "rename names no action", old: "rename: git.rename,", replacement: "rename: git.nothing,", key: "contributes.folders.rename"},
		{name: "icon names no action", old: "icon: git.change-icon,", replacement: "icon: git.nothing,", key: "contributes.folders.icon"},
		{name: "remove names no action", old: "remove: git.remove }", replacement: "remove: git.nothing }", key: "contributes.folders.remove"},
		{name: "on close names no action", old: "on-close: git.discard-done", replacement: "on-close: git.nothing", key: "contributes.actions[2].opens.on-close"},
		{name: "attachment opens no action", old: "views:    []", replacement: `views:    []
  attachment-types: [{ id: a, title: A, icon: x, mime: [image/png], open: git.nothing }]`, key: "contributes.attachment-types[0].open"},
		{name: "handler repeats an action", old: "handlers: [git.new-thread,", replacement: "handlers: [git.detach, git.new-thread,", key: "contributes.actions"},
		{name: "command repeats an action", old: "{ id: git.openReview,", replacement: "{ id: git.detach,", key: "contributes.actions"},
	})
}
