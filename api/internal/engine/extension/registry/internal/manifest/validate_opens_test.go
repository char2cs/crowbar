package manifest_test

import (
	"testing"
)

func TestValidateOpens(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "modal not declared", old: "opens: { modal: discard,", replacement: "opens: { modal: nothing,", key: "contributes.actions[2].opens.modal"},
		{name: "ide tab not declared", old: "opens: { ide-tab: review }", replacement: "opens: { ide-tab: nothing }", key: "contributes.commands[0].opens.ide-tab"},
		{name: "sidebar not declared", old: "opens: { sidebar: changes }", replacement: "opens: { sidebar: nothing }", key: "contributes.commands[1].opens.sidebar"},
		{name: "new thread with unknown mode", old: `opens: { new-thread: { mode: import } } }
    - { id: git.lock`, replacement: `opens: { new-thread: { mode: clone } } }
    - { id: git.lock`, key: "contributes.actions[3].opens.new-thread.mode"},
		{name: "opens nothing", old: "opens: { ide-tab: review }", replacement: "opens: {}", key: "contributes.commands[0].opens"},
		{name: "opens two targets", old: "opens: { ide-tab: review }", replacement: "opens: { ide-tab: review, sidebar: changes }", key: "contributes.commands[0].opens"},
		{name: "on close without modal", old: "opens: { ide-tab: review }", replacement: "opens: { ide-tab: review, on-close: git.status }", key: "contributes.commands[0].opens"},
		{name: "command opening a modal", old: "opens: { ide-tab: review }", replacement: "opens: { modal: discard }", key: "contributes.commands[0].opens.modal"},
	})
}
