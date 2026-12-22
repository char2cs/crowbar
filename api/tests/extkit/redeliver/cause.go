package redeliver

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/space"
	"github.com/char2cs/crowbar/api/tests/extkit/subject"
)

type redeliverCause struct {
	opensSpace bool
	fire       func(context.Context, *session.Session, subject.Subject, string, *causeKeys) error
}

func causeOf(
	event string,
) (
	cause redeliverCause,
	err error,
) {
	switch event {
	case eventSpaceOpened:
		return redeliverCause{opensSpace: true, fire: openSpace}, nil
	case eventThreadCreate:
		return redeliverCause{fire: createThread}, nil
	case eventThreadChanged:
		return redeliverCause{fire: renameThread}, nil
	case eventThreadMoved:
		return redeliverCause{fire: moveThread}, nil
	case eventThreadOpened:
		return redeliverCause{fire: openThread}, nil
	case eventFolderDeleted:
		return redeliverCause{fire: deleteFolder}, nil
	case eventFsChanged:
		return redeliverCause{fire: writeFile}, nil
	default:
		return redeliverCause{}, fmt.Errorf("event %s: %w", event, ErrNoCause)
	}
}

func openSpace(
	ctx context.Context,
	s *session.Session,
	_ subject.Subject,
	_ string,
	_ *causeKeys,
) error {
	_, err := space.CreateSpace(ctx, s)
	return err
}
