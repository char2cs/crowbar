package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/migrate"
)

type MigrateNotices struct {
	store client
}

func NewMigrateNotices(imports Imports) MigrateNotices {
	return MigrateNotices{store: client{imports: imports}}
}

func (n MigrateNotices) Set(
	thread string,
	value migrate.Notice,
) error {
	params := paramPairs(value.Params, func(param migrate.Param) [2]string { return [2]string{param.Key, param.Value} })
	return notice{text: value.Text, tone: string(value.Tone), turnID: value.TurnID, params: params}.set(n.store, thread)
}
