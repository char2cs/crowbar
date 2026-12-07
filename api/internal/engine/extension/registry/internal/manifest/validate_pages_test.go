package manifest_test

import (
	"testing"
)

func TestValidatePages(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "ide tab without title", old: "title: Branch review,", replacement: `title: "",`, key: "contributes.ide-tabs[0].title"},
		{name: "ide tab with unknown when", old: "entry: ui/index.html#review, when: thread", replacement: "entry: ui/index.html#review, when: never", key: "contributes.ide-tabs[0].when"},
		{name: "ide tab repeated", old: "ide-tabs: [{ id: review, title: Branch review, icon: git-pull-request, entry: ui/index.html#review, when: thread }]", replacement: "ide-tabs: [{ id: review, title: A, icon: x, entry: ui/index.html#review, when: thread }, { id: review, title: B, icon: x, entry: ui/index.html#review, when: any }]", key: "contributes.ide-tabs"},
		{name: "view with unknown target", old: "views:    []", replacement: "views:    [{ id: v, entry: ui/index.html#v, for: space }]", key: "contributes.views[0].for"},
		{name: "view without id", old: "views:    []", replacement: `views:    [{ id: "", entry: ui/index.html#v, for: folder }]`, key: "contributes.views[0].id"},
		{name: "two thread views", old: "views:    []", replacement: "views:    [{ id: a, entry: ui/index.html#a, for: thread }, { id: b, entry: ui/index.html#b, for: thread }]", key: "contributes.views"},
		{name: "view repeated", old: "views:    []", replacement: "views:    [{ id: a, entry: ui/index.html#a, for: folder }, { id: a, entry: ui/index.html#b, for: folder }]", key: "contributes.views"},
		{name: "sidebar without icon", old: "icon: git-diff,", replacement: `icon: "",`, key: "contributes.sidebars[0].icon"},
		{name: "sidebar entry not listed", old: "entry: ui/index.html#changes", replacement: "entry: ui/none.html#changes", key: "contributes.sidebars[0].entry"},
		{name: "sidebar repeated", old: "sidebars: [{ id: changes, title: Changes, icon: git-diff, entry: ui/index.html#changes }]", replacement: "sidebars: [{ id: changes, title: C, icon: x, entry: ui/index.html#changes }, { id: changes, title: D, icon: x, entry: ui/index.html#changes }]", key: "contributes.sidebars"},
	})
}
