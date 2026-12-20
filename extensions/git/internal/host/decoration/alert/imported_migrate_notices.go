package alert

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/report"
)

type importedMigrateNotices struct {
	store surface.Client
}

func (n importedMigrateNotices) Set(
	thread string,
	value report.Notice,
) error {
	params := paramPairs(value.Params, func(param report.Param) [2]string { return [2]string{param.Key, param.Value} })
	return notice{text: value.Text, tone: string(value.Tone), turnID: value.TurnID, params: params}.Set(n.store, thread)
}

func NewMigrateNotices(imports surface.Imports) MigrateNotices {
	return importedMigrateNotices{store: surface.Client{Imports: imports}}
}
