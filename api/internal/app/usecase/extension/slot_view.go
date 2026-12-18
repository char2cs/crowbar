package extension

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/slot"
	"github.com/char2cs/crowbar/api/internal/app/model"
	engine "github.com/char2cs/crowbar/api/internal/engine/extension"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func slotViewOf(
	contribution slot.Contribution,
) (
	view model.SlotView,
) {
	view = model.SlotView{
		Extension: string(contribution.Extension),
		Status:    string(contribution.Status),
	}
	if contribution.Status == slot.StatusReady {
		footer := footerViewOf(contribution.Footer)
		view.Footer = &footer
	}
	return view
}

func footerViewOf(
	footer wittypes.Footer,
) (
	view model.SlotFooterView,
) {
	view = model.SlotFooterView{
		Fields: make([]model.SlotFieldView, 0, len(footer.Fields)),
		Submit: footer.Submit,
	}
	for _, field := range footer.Fields {
		view.Fields = append(view.Fields, fieldViewOf(field))
	}
	return view
}

func fieldViewOf(
	field engine.Field,
) (
	view model.SlotFieldView,
) {
	view = model.SlotFieldView{
		ID:          field.Id,
		Label:       field.Label,
		Kind:        "text",
		Required:    field.Required,
		Default:     field.Default,
		Placeholder: field.Placeholder,
		Pattern:     field.Pattern,
	}
	if field.ShowIf != nil {
		view.ShowIf = &model.SlotShowIfView{Field: field.ShowIf.F0, Value: field.ShowIf.F1}
	}
	switch kind := field.Kind.(type) {
	case engine.FieldKindToggle:
		view.Kind = "toggle"
		view.Toggle = &kind.Value
	case engine.FieldKindSelect:
		view.Kind = "select"
		view.Options, view.OptionsAction = optionsViewOf(kind.Value)
	case engine.FieldKindMultiselect:
		view.Kind = "multiselect"
		view.Options, view.OptionsAction = optionsViewOf(kind.Value)
	}
	return view
}

func optionsViewOf(
	source engine.OptionsSource,
) (
	options []model.SlotChoiceView,
	action *string,
) {
	switch source := source.(type) {
	case engine.OptionsSourceFixed:
		options = make([]model.SlotChoiceView, 0, len(source.Value))
		for _, choice := range source.Value {
			options = append(options, model.SlotChoiceView{
				Value:   choice.Value,
				Label:   choice.Label,
				Icon:    choice.Icon,
				Enabled: choice.Enabled,
			})
		}
	case engine.OptionsSourceFromAction:
		action = &source.Value
	}
	return options, action
}
