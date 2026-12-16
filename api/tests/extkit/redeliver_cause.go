package extkit

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

type causeKeys struct {
	thread  string
	folder  string
	request string
	file    string
	target  string
}

func newCauseKeys(
	target string,
) *causeKeys {
	return &causeKeys{
		target:  target,
		thread:  uuid.NewString(),
		folder:  uuid.NewString(),
		request: uuid.NewString(),
		file:    uuid.NewString(),
	}
}

type redeliverCause struct {
	opensSpace bool
	fire       func(context.Context, *HarnessSession, RerunSubject, string, *causeKeys) error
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
	s *HarnessSession,
	_ RerunSubject,
	_ string,
	_ *causeKeys,
) error {
	_, err := s.createSpace(ctx)
	return err
}
