//go:build roundtrip

package roundtrip

import (
	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings"
)

func bareField(
	id string,
	kind bindings.FieldKind,
) bindings.Field {
	return bindings.Field{Id: id, Label: id, Kind: kind}
}

func textField() bindings.Field {
	field := bareField("name", bindings.FieldKindText{})
	field.Required = true
	field.Default = ptr("d")
	field.Placeholder = ptr("p")
	field.Pattern = ptr("^a+$")
	field.ShowIf = &bindings.Tuple2[string, string]{F0: "other", F1: "yes"}
	return field
}

func SlotItems() [][]bindings.SlotItem {
	fixed := bindings.OptionsSourceFixed{Value: []bindings.Choice{
		{Value: "a", Label: "label-a", Icon: ptr("icon"), Enabled: true},
		{Value: "b", Label: "label-b"},
	}}
	footer := bindings.Footer{
		Fields: []bindings.Field{
			textField(),
			bareField("on", bindings.FieldKindToggle{Value: true}),
			bareField("off", bindings.FieldKindToggle{Value: false}),
			bareField("one", bindings.FieldKindSelect{Value: fixed}),
			bareField("many", bindings.FieldKindMultiselect{Value: bindings.OptionsSourceFromAction{Value: "opts"}}),
		},
		Submit: "go",
	}
	return [][]bindings.SlotItem{{bindings.SlotItemFooter{Value: footer}}, {}}
}
