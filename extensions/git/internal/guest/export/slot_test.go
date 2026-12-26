package export_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"

	"go.bytecodealliance.org/cm"

	witguest "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/choice"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/form"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/slot"
)

func fieldsSlot(call invocation.Call) (
	items []slot.Item,
	err error,
) {
	if call.Params["mode"] == "denied" {
		return nil, problem.Error{Kind: problem.KindNeedsApproval, Message: "process:git"}
	}
	return []slot.Item{{Footer: form.Footer{Submit: "Create", Fields: footerFields()}}}, nil
}

func footerFields() []form.Field {
	text, icon := "main", "git-branch"
	return []form.Field{
		{ID: "name", Label: "Name", Kind: form.FieldKind{Type: form.FieldText}, Required: true, Default: &text, ShowIf: &form.ShowIf{Field: "mode", Value: "new"}},
		{ID: "flag", Label: "Flag", Kind: form.FieldKind{Type: form.FieldToggle, Toggle: true}},
		{ID: "base", Label: "Base", Kind: form.FieldKind{Type: form.FieldSelect, Options: choice.OptionsSource{Fixed: []choice.Choice{{Value: "main", Label: "main", Icon: &icon, Enabled: true}}}}},
		{ID: "many", Label: "Many", Kind: form.FieldKind{Type: form.FieldMultiselect, Options: choice.OptionsSource{FromAction: "git.remote-branches"}}},
	}
}

func slotFields(t *testing.T) []types.Field {
	t.Helper()
	bound(guest.Routes{Slots: map[string]route.SlotFunc{"new-thread.footer": fieldsSlot}})
	contexts := cm.ToList([]types.Context{{}})
	rows := witguest.Exports.Slot("new-thread.footer", contexts).Slice()
	requireEqual(t, len(rows), 1)
	footer := rows[0].Slice()[0].Footer()
	requireEqual(t, footer.Submit, "Create")
	return footer.Fields.Slice()
}

func TestSlotEncodesTextField(t *testing.T) {
	field := slotFields(t)[0]
	requireEqual(t, field.ID, "name")
	requireEqual(t, field.Required, true)
	requireEqual(t, field.Kind.Text(), true)
	requireEqual(t, field.Default.Value(), "main")
	requireEqual(t, field.Placeholder.None(), true)
	requireEqual(t, field.Pattern.None(), true)
	requireEqual(t, field.ShowIf.Value(), [2]string{"mode", "new"})
}

func TestSlotEncodesToggleField(t *testing.T) {
	field := slotFields(t)[1]
	requireEqual(t, *field.Kind.Toggle(), true)
	requireEqual(t, field.ShowIf.None(), true)
}

func TestSlotEncodesSelectField(t *testing.T) {
	choices := slotFields(t)[2].Kind.Select().Fixed().Slice()
	requireEqual(t, len(choices), 1)
	requireEqual(t, choices[0].Value, "main")
	requireEqual(t, choices[0].Icon.Value(), "git-branch")
	requireEqual(t, choices[0].Enabled, true)
}

func TestSlotEncodesMultiselectFromAction(t *testing.T) {
	source := slotFields(t)[3].Kind.Multiselect().FromAction()
	requireEqual(t, *source, "git.remote-branches")
}

func slotSizes(
	surface string,
	contexts cm.List[types.Context],
) (sizes []int) {
	for _, row := range witguest.Exports.Slot(surface, contexts).Slice() {
		sizes = append(sizes, len(row.Slice()))
	}
	return sizes
}

func TestSlotAnswersEveryContext(t *testing.T) {
	bound(guest.Routes{Slots: map[string]route.SlotFunc{"new-thread.footer": fieldsSlot}})
	contexts := cm.ToList([]types.Context{
		{Params: cm.ToList([][2]string{{"mode", "import"}})},
		{Params: cm.ToList([][2]string{{"mode", "denied"}})},
	})
	cases := []struct {
		name    string
		surface string
		want    []int
	}{
		{"routed surface", "new-thread.footer", []int{1, 0}},
		{"unknown surface", "other", []int{0, 0}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireEqual(t, slotSizes(tc.surface, contexts), tc.want)
		})
	}
}
