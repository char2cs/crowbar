package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/option"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
	row "github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
)

type importedSchedule struct {
	store surface.Client
}

func NewSchedule(imports surface.Imports) Schedule {
	return importedSchedule{store: surface.New(imports)}
}

func (s importedSchedule) Clear(
	target row.Target,
	drawn string,
) error {
	encoded, err := option.EncodeTarget(string(target.Kind), target.ID, target.Path)
	if err != nil {
		return err
	}
	return s.store.Clear(encoded, drawn)
}
