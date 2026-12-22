package redeliver

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/space"
	"github.com/char2cs/crowbar/api/tests/extkit/stream"
	"github.com/char2cs/crowbar/api/tests/extkit/tree"
)

const (
	threadRenamePathFormat    = "/v1/spaces/%s/threads/%s/rename"
	threadPlacementPathFormat = "/v1/spaces/%s/threads/%s/placement"
	chatScopeFormat           = "chat:%s"
	titleKey                  = "title"
	parentKey                 = "parentId"
	indexKey                  = "index"
	requestKey                = "requestId"
	redeliverTitle            = "extkit redeliver"
)

func createBare(
	ctx context.Context,
	s *session.Session,
	spaceID string,
	id string,
	folder string,
) (
	thread string,
	err error,
) {
	var created struct {
		ID string `json:"id"`
	}
	path := fmt.Sprintf(space.ThreadsPathFormat, spaceID)
	if err = s.Client().Call(ctx, http.MethodPost, path, space.ThreadBody(id, folder, ""), &created); err != nil {
		return "", fmt.Errorf("create thread in %s: %w", spaceID, err)
	}
	thread = created.ID
	return thread, nil
}

func ownedThread(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
	spaceID string,
	id string,
) (
	thread string,
	err error,
) {
	layout, err := tree.Read(ctx, s, spaceID)
	if err != nil {
		return "", err
	}
	folder, _ := layout.FirstOwned(subj.ID)
	return createBare(ctx, s, spaceID, id, folder)
}

func createThread(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
	spaceID string,
	keys *causeKeys,
) error {
	_, err := ownedThread(ctx, s, subj, spaceID, keys.thread)
	return err
}

func renameThread(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
	spaceID string,
	keys *causeKeys,
) error {
	thread, err := ownedThread(ctx, s, subj, spaceID, keys.thread)
	if err != nil {
		return err
	}
	path := fmt.Sprintf(threadRenamePathFormat, spaceID, thread)
	return s.Client().Call(ctx, http.MethodPost, path, map[string]string{titleKey: redeliverTitle}, nil)
}

func moveThread(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
	spaceID string,
	keys *causeKeys,
) error {
	thread, err := ownedThread(ctx, s, subj, spaceID, keys.thread)
	if err != nil {
		return err
	}
	if err = createUserFolder(ctx, s, spaceID, keys.folder); err != nil {
		return err
	}
	body := map[string]any{parentKey: keys.folder, indexKey: 0, requestKey: keys.request}
	path := fmt.Sprintf(threadPlacementPathFormat, spaceID, thread)
	return s.Client().Call(ctx, http.MethodPatch, path, body, nil)
}

func openThread(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
	spaceID string,
	keys *causeKeys,
) (
	err error,
) {
	thread, err := ownedThread(ctx, s, subj, spaceID, keys.thread)
	if err != nil {
		return err
	}
	feed, err := stream.OpenStream(ctx, s)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, feed.Close()) }()
	if err = feed.Subscribe(fmt.Sprintf(chatScopeFormat, thread)); err != nil {
		return err
	}
	return feed.AwaitFrame(ctx)
}
