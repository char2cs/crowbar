package extension

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/slot"
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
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
	footer runtime.Footer,
) (
	view model.SlotFooterView,
) {
	view = model.SlotFooterView{
		Fields: make([]model.SlotFieldView, 0, len(footer.Fields)),
		Submit: footer.Submit,
	}
	for _, field := range footer.Fields {
		fieldView := model.SlotFieldView{
			ID:          field.Id,
			Label:       field.Label,
			Required:    field.Required,
			Default:     field.Default,
			Placeholder: field.Placeholder,
			Pattern:     field.Pattern,
		}
		if field.ShowIf != nil {
			fieldView.ShowIf = &model.SlotShowIfView{Field: field.ShowIf.F0, Value: field.ShowIf.F1}
		}
		view.Fields = append(view.Fields, fieldView)
	}
	return view
}
