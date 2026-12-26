package composer

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"

func Typing(
	d *mapping.AliasDescriptor,
) (
	*mapping.AliasDescriptorPromptTypeSpec,
	bool,
) {
	submit := d.Presentation.PromptSubmit
	if submit == nil || submit.Type == nil {
		return nil, false
	}
	return submit.Type, true
}
