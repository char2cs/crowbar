package lock

import (
	badge "github.com/char2cs/crowbar/extensions/git/internal/lock/badge"
)

type Badges interface {
	Set(folder string, items []badge.Badge) error
	Clear(folder string) error
}
