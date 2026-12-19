package alert

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/surface"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/report"
)

type MigrateNotices interface {
	Set(thread string, value report.Notice) error
}

type migrateNotices struct {
	store surface.Client
}

func NewMigrateNotices(imports surface.Imports) MigrateNotices {
	return migrateNotices{store: surface.Client{Imports: imports}}
}

func (n migrateNotices) Set(
	thread string,
	value report.Notice,
) error {
	params := paramPairs(value.Params, func(param report.Param) [2]string { return [2]string{param.Key, param.Value} })
	return notice{text: value.Text, tone: string(value.Tone), turnID: value.TurnID, params: params}.Set(n.store, thread)
}
