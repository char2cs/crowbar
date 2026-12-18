package panel_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/form"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/where"
)

type defaultCase struct {
	name      string
	params    map[string]string
	wantWhere string
}

func (tc defaultCase) run(t *testing.T) {
	r := rootfix.NewRig(t)
	items, err := r.Service.Slot(invocation.Call{FolderKey: r.RepoKey(), Params: tc.params})
	if err != nil {
		t.Fatalf("slot: %v", err)
	}
	where := items[0].Footer.Fields[0]
	rootfix.RequireEqual(t, *where.Default, tc.wantWhere)
	rootfix.RequireEqual(t, where.Kind.Options.Fixed[0].Label, "main · this worktree")
}

func TestFooterDefaults(t *testing.T) {
	cases := []defaultCase{
		{name: "new mode", wantWhere: string(where.Worktree)},
		{name: "import mode", params: map[string]string{"mode": "import"}, wantWhere: string(where.Import)},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestFooterFields(t *testing.T) {
	r := rootfix.NewRig(t)
	items, err := r.Service.Slot(invocation.Call{FolderKey: r.RepoKey()})
	if err != nil {
		t.Fatalf("slot: %v", err)
	}
	footer := items[0].Footer
	rootfix.RequireEqual(t, footer.Submit, "git.new-thread")
	ids := make([]string, 0, len(footer.Fields))
	for _, field := range footer.Fields {
		ids = append(ids, field.ID)
	}
	if want := []string{"where", "name", "remote", "lock"}; !slices.Equal(ids, want) {
		t.Fatalf("fields = %v, want %v", ids, want)
	}
	values := make([]string, 0, 3)
	for _, choice := range footer.Fields[0].Kind.Options.Fixed {
		values = append(values, choice.Value)
	}
	if want := []string{"this-worktree", "new-branch", "import"}; !slices.Equal(values, want) {
		t.Fatalf("choices = %v, want %v", values, want)
	}
}

func TestFooterFieldVisibility(t *testing.T) {
	r := rootfix.NewRig(t)
	items, err := r.Service.Slot(invocation.Call{FolderKey: r.RepoKey()})
	if err != nil {
		t.Fatalf("slot: %v", err)
	}
	fields := items[0].Footer.Fields
	rootfix.RequireEqual(t, fields[1].ShowIf.Value, "new-branch")
	rootfix.RequireEqual(t, fields[2].ShowIf.Value, "import")
	rootfix.RequireEqual(t, fields[2].Kind.Options.FromAction, "git.remote-branches")
	rootfix.RequireEqual(t, *fields[2].Placeholder, "Fetching branches from the remote…")
	rootfix.RequireEqual(t, fields[3].ShowIf.Value, "import")
	rootfix.RequireEqual(t, fields[3].Kind.Type, form.FieldToggle)
}
