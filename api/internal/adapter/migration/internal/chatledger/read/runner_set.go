package read

import (
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat"
)

type RunnerSet map[string]bool

func Adopted(chat chat.Chat) (out RunnerSet) {
	out = RunnerSet{}
	for _, r := range chat.Runners {
		out[r.ID] = true
	}
	return out
}
