package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/thread"
)

type ThreadWriter interface {
	Post(
		owner string,
		in thread.Posting,
	) (
		thread thread.Thread,
		err error,
	)
	Reply(
		owner string,
		id string,
		in thread.Comment,
	) error
	Resolve(
		owner string,
		id string,
	) error
}
