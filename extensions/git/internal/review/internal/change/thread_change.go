package change

import (
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/discussion"
)

type ThreadChange func(
	thread discussion.Thread,
) (
	next discussion.Thread,
	err error,
)
