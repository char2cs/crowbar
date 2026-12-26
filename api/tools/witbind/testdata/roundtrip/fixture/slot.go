//go:build roundtrip

package fixture

import (
	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/verify"
)

func bareField(
	id string,
	kind rttypes.FieldKind,
) rttypes.Field {
	return rttypes.Field{Id: id, Label: id, Kind: kind}
}

func textField() rttypes.Field {
	field := bareField("name", rttypes.FieldKindText{})
	field.Required = true
	field.Default = verify.Ptr("d")
	field.Placeholder = verify.Ptr("p")
	field.Pattern = verify.Ptr("^a+$")
	field.ShowIf = &rtabi.Tuple2[string, string]{F0: "other", F1: "yes"}
	return field
}

func SlotItems() [][]rttypes.SlotItem {
	fixed := rttypes.OptionsSourceFixed{Value: []rttypes.Choice{
		{Value: "a", Label: "label-a", Icon: verify.Ptr("icon"), Enabled: true},
		{Value: "b", Label: "label-b"},
	}}
	footer := rttypes.Footer{
		Fields: []rttypes.Field{
			textField(),
			bareField("on", rttypes.FieldKindToggle{Value: true}),
			bareField("off", rttypes.FieldKindToggle{Value: false}),
			bareField("one", rttypes.FieldKindSelect{Value: fixed}),
			bareField("many", rttypes.FieldKindMultiselect{Value: rttypes.OptionsSourceFromAction{Value: "opts"}}),
		},
		Submit: "go",
	}
	return [][]rttypes.SlotItem{{rttypes.SlotItemFooter{Value: footer}}, {}}
}
