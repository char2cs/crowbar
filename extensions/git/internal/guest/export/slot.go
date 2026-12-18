package export

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/choice"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/form"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/slot"
)

func encodeSlots(rows [][]slot.Item) cm.List[cm.List[types.SlotItem]] {
	encoded := make([]cm.List[types.SlotItem], 0, len(rows))
	for _, items := range rows {
		row := make([]types.SlotItem, 0, len(items))
		for _, item := range items {
			row = append(row, types.SlotItemFooter(encodeFooter(item.Footer)))
		}
		encoded = append(encoded, cm.ToList(row))
	}
	return cm.ToList(encoded)
}

func encodeFooter(footer form.Footer) types.Footer {
	fields := make([]types.Field, 0, len(footer.Fields))
	for _, field := range footer.Fields {
		fields = append(fields, encodeField(field))
	}
	return types.Footer{Fields: cm.ToList(fields), Submit: footer.Submit}
}

func encodeField(field form.Field) (encoded types.Field) {
	encoded = types.Field{
		ID:          field.ID,
		Label:       field.Label,
		Kind:        encodeFieldKind(field.Kind),
		Required:    field.Required,
		Default:     optional(field.Default),
		Placeholder: optional(field.Placeholder),
		Pattern:     optional(field.Pattern),
		ShowIf:      cm.None[[2]string](),
	}
	if field.ShowIf != nil {
		encoded.ShowIf = cm.Some([2]string{field.ShowIf.Field, field.ShowIf.Value})
	}
	return encoded
}

func encodeFieldKind(kind form.FieldKind) types.FieldKind {
	switch kind.Type {
	case form.FieldToggle:
		return types.FieldKindToggle(kind.Toggle)
	case form.FieldSelect:
		return types.FieldKindSelect(encodeOptions(kind.Options))
	case form.FieldMultiselect:
		return types.FieldKindMultiselect(encodeOptions(kind.Options))
	case form.FieldText:
		return types.FieldKindText()
	}
	return types.FieldKindText()
}

func encodeOptions(source choice.OptionsSource) types.OptionsSource {
	if source.FromAction != "" {
		return types.OptionsSourceFromAction(source.FromAction)
	}
	choices := make([]types.Choice, 0, len(source.Fixed))
	for _, choice := range source.Fixed {
		choices = append(choices, types.Choice{
			Value:   choice.Value,
			Label:   choice.Label,
			Icon:    optional(choice.Icon),
			Enabled: choice.Enabled,
		})
	}
	return types.OptionsSourceFixed(cm.ToList(choices))
}

func optional(value *string) cm.Option[string] {
	if value == nil {
		return cm.None[string]()
	}
	return cm.Some(*value)
}
