package manifest_test

import (
	"testing"
)

func TestValidateDeclared(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "unknown decoration surface", old: "decorations: [row.subtitle,", replacement: "decorations: [row.nothing,", key: "contributes.decorations"},
		{name: "decoration repeated", old: "decorations: [row.subtitle, row.badges,", replacement: "decorations: [row.subtitle, row.subtitle, row.badges,", key: "contributes.decorations"},
		{name: "unknown slot", old: "slots:       [new-thread.footer]", replacement: "slots:       [composer.top]", key: "contributes.slots"},
		{name: "unknown constraint", old: "constraints: [move, file-write]", replacement: "constraints: [move, copy]", key: "contributes.constraints"},
		{name: "handler with space", old: "handlers: [git.new-thread,", replacement: `handlers: ["git new",`, key: "contributes.handlers"},
	})
}
