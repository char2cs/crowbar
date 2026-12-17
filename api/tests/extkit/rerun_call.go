package extkit

import (
	"context"
	"fmt"
)

func resolveCall(
	action HarnessAction,
	call HarnessAction,
	bound map[string]string,
) (
	resolved HarnessAction,
	err error,
) {
	if call, err = resolveSeed(call, bound); err != nil {
		return HarnessAction{}, fmt.Errorf("call %s: %w", action.ID, err)
	}
	if len(call.Values) > 0 {
		action.Values = call.Values
	}
	if call.FolderID != "" {
		action.FolderID = call.FolderID
	}
	if call.ThreadID != "" {
		action.ThreadID = call.ThreadID
	}
	return action, nil
}

func (s *HarnessSession) setupFor(
	ctx context.Context,
	subject RerunSubject,
	id string,
	space string,
	bound map[string]string,
) error {
	return s.seedAll(ctx, subject.ID, space, subject.Setup[id], bound)
}
