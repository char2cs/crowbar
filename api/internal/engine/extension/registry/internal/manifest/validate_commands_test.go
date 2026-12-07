package manifest_test

import (
	"testing"
)

func TestValidateCommands(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "command id with space", old: "{ id: git.openReview,", replacement: `{ id: "git open",`, key: "contributes.commands[0].id"},
		{name: "command without title", old: "title: Open branch review,", replacement: `title: "",`, key: "contributes.commands[0].title"},
		{name: "command with unknown when", old: "title: Open branch review, when: thread", replacement: "title: Open branch review, when: always", key: "contributes.commands[0].when"},
	})
}
