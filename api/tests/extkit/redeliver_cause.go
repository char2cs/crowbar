package extkit

import (
	"context"
	"fmt"
	"net/http"
)

type redeliverCause struct {
	opensSpace bool
	fire       func(context.Context, *HarnessSession, RerunSubject, string) error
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
	default:
		return redeliverCause{}, fmt.Errorf("event %s: %w", event, ErrNoCause)
	}
}

func openSpace(
	ctx context.Context,
	s *HarnessSession,
	_ RerunSubject,
	_ string,
) error {
	_, err := s.createSpace(ctx)
	return err
}

func createThread(
	ctx context.Context,
	s *HarnessSession,
	subject RerunSubject,
	space string,
) error {
	tree, err := s.tree(ctx, space)
	if err != nil {
		return err
	}
	folder, _ := tree.firstOwned(subject.ID)
	body := map[string]string{folderKey: folder, promptKey: redeliverPrompt}
	return s.client.Call(ctx, http.MethodPost, fmt.Sprintf(threadsPathFormat, space), body, nil)
}
