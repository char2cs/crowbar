package read

import (
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat"
)

type RunnerSet map[string]struct{}

func Adopted(legacyChat chat.Chat) (out RunnerSet) {
	out = RunnerSet{}
	for _, r := range legacyChat.Runners {
		out[r.ID] = struct{}{}
	}
	return out
}
