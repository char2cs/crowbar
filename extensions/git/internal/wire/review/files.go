package review

import (
	"fmt"
	"sync"

	appsession "github.com/char2cs/crowbar/extensions/git/internal/app/session"
	"github.com/char2cs/crowbar/extensions/git/internal/app/space/ancestry"
	port "github.com/char2cs/crowbar/extensions/git/internal/review/port"
	source "github.com/char2cs/crowbar/extensions/git/internal/side/source"
)

type files struct {
	calls appsession.Session
	refs  ancestry.BaseRefs
	sides Sides
}

func NewFiles(
	calls appsession.Session,
	refs ancestry.BaseRefs,
	sides Sides,
) port.Files {
	return files{calls: calls, refs: refs, sides: sides}
}

func (f files) Opened() func(path string) (
	texts source.Texts,
	err error,
) {
	call := f.calls.Current()
	resolve := func() (
		ref string,
		err error,
	) {
		return f.refs.Base(call)
	}
	base := sync.OnceValues(resolve)
	return func(path string) (
		texts source.Texts,
		err error,
	) {
		if call.CWD == "" {
			return source.Texts{}, nil
		}
		ref, err := base()
		if err != nil {
			return source.Texts{}, fmt.Errorf("review: base of %s: %w", path, err)
		}
		return f.sides.Read(call.CWD, ref, path, "")
	}
}
