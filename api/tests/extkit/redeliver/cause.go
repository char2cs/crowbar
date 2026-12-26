package redeliver

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/space"
)

type cause struct {
	opensSpace bool
	fire       func(context.Context, *session.Session, manifest.Subject, string, *causeKeys) error
}

func causeOf(
	event string,
) (
	chosen cause,
	err error,
) {
	switch event {
	case eventSpaceOpened:
		return cause{opensSpace: true, fire: openSpace}, nil
	case eventThreadCreate:
		return cause{fire: createThread}, nil
	case eventThreadChanged:
		return cause{fire: renameThread}, nil
	case eventThreadMoved:
		return cause{fire: moveThread}, nil
	case eventThreadOpened:
		return cause{fire: openThread}, nil
	case eventFolderDeleted:
		return cause{fire: deleteFolder}, nil
	case eventFsChanged:
		return cause{fire: writeFile}, nil
	default:
		return cause{}, fmt.Errorf("event %s: %w", event, ErrNoCause)
	}
}

func openSpace(
	ctx context.Context,
	s *session.Session,
	_ manifest.Subject,
	_ string,
	_ *causeKeys,
) error {
	_, err := space.CreateSpace(ctx, s)
	return err
}
