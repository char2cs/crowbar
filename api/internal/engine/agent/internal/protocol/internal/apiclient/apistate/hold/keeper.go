package hold

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/apiframe"

type Keeper interface {
	Store(
		field string,
		text string,
	)
	Restore(
		field string,
		prior apiframe.HeldValue,
	)
	Withdraw(capture map[string]string) map[string]apiframe.HeldValue
}
