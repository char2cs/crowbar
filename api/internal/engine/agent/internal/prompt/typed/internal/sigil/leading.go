package sigil

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"

func Leading(
	d *mapping.AliasDescriptor,
) (
	chars []string,
	escape string,
) {
	submit := d.Presentation.PromptSubmit
	if submit == nil || submit.LeadingSigils == nil {
		return nil, ""
	}
	return submit.LeadingSigils.Chars, submit.LeadingSigils.Escape
}
