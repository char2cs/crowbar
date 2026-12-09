package export_test

import (
	"testing"

	"go.bytecodealliance.org/cm"

	witguest "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func fieldsSlot(call guest.Call) (
	items []guest.SlotItem,
	err error,
) {
	if call.Params["mode"] == "denied" {
		return nil, guest.NeedsApproval("process:git")
	}
	return []guest.SlotItem{{Footer: guest.Footer{Submit: "Create", Fields: footerFields()}}}, nil
}

func footerFields() []guest.Field {
	text, icon := "main", "git-branch"
	return []guest.Field{
		{ID: "name", Label: "Name", Kind: guest.FieldKind{Type: guest.FieldText}, Required: true, Default: &text, ShowIf: &guest.ShowIf{Field: "mode", Value: "new"}},
		{ID: "flag", Label: "Flag", Kind: guest.FieldKind{Type: guest.FieldToggle, Toggle: true}},
		{ID: "base", Label: "Base", Kind: guest.FieldKind{Type: guest.FieldSelect, Options: guest.OptionsSource{Fixed: []guest.Choice{{Value: "main", Label: "main", Icon: &icon, Enabled: true}}}}},
		{ID: "many", Label: "Many", Kind: guest.FieldKind{Type: guest.FieldMultiselect, Options: guest.OptionsSource{FromAction: "git.remote-branches"}}},
	}
}

func slotFields(t *testing.T) []types.Field {
	t.Helper()
	bound(guest.Routes{Slots: map[string]guest.SlotFunc{"new-thread.footer": fieldsSlot}})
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
	bound(guest.Routes{Slots: map[string]guest.SlotFunc{"new-thread.footer": fieldsSlot}})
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
