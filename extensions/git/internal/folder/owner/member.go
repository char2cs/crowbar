package owner

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

type Member struct {
	store.Entry
	Owner Owner
}
