package extkit

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

const (
	threadRenamePathFormat    = "/v1/spaces/%s/threads/%s/rename"
	threadPlacementPathFormat = "/v1/spaces/%s/threads/%s/placement"
	chatScopeFormat           = "chat:%s"
	titleKey                  = "title"
	parentKey                 = "parentId"
	indexKey                  = "index"
	requestKey                = "requestId"
	surfaceKey                = "surface"
	surfaceChat               = "chat"
	redeliverTitle            = "extkit redeliver"
)

func threadBody(
	id string,
	folder string,
	prompt string,
) (
	body map[string]string,
) {
	body = map[string]string{idKey: id, surfaceKey: surfaceChat}
	if folder != "" {
		body[folderKey] = folder
	}
	if prompt != "" {
		body[promptKey] = prompt
	}
	return body
}

func (s *HarnessSession) createBare(
	ctx context.Context,
	space string,
	id string,
	folder string,
) (
	thread string,
	err error,
) {
	var created struct {
		ID string `json:"id"`
	}
	path := fmt.Sprintf(threadsPathFormat, space)
	if err = s.client.Call(ctx, http.MethodPost, path, threadBody(id, folder, ""), &created); err != nil {
		return "", fmt.Errorf("create thread in %s: %w", space, err)
	}
	thread = created.ID
	return thread, nil
}

func (s *HarnessSession) ownedThread(
	ctx context.Context,
	subject RerunSubject,
	space string,
	id string,
) (
	thread string,
	err error,
) {
	tree, err := s.tree(ctx, space)
	if err != nil {
		return "", err
	}
	folder, _ := tree.firstOwned(subject.ID)
	return s.createBare(ctx, space, id, folder)
}

func createThread(
	ctx context.Context,
	s *HarnessSession,
	subject RerunSubject,
	space string,
	keys *causeKeys,
) error {
	_, err := s.ownedThread(ctx, subject, space, keys.thread)
	return err
}

func renameThread(
	ctx context.Context,
	s *HarnessSession,
	subject RerunSubject,
	space string,
	keys *causeKeys,
) error {
	thread, err := s.ownedThread(ctx, subject, space, keys.thread)
	if err != nil {
		return err
	}
	path := fmt.Sprintf(threadRenamePathFormat, space, thread)
	return s.client.Call(ctx, http.MethodPost, path, map[string]string{titleKey: redeliverTitle}, nil)
}

func moveThread(
	ctx context.Context,
	s *HarnessSession,
	subject RerunSubject,
	space string,
	keys *causeKeys,
) error {
	thread, err := s.ownedThread(ctx, subject, space, keys.thread)
	if err != nil {
		return err
	}
	if err = s.createUserFolder(ctx, space, keys.folder); err != nil {
		return err
	}
	body := map[string]any{parentKey: keys.folder, indexKey: 0, requestKey: keys.request}
	path := fmt.Sprintf(threadPlacementPathFormat, space, thread)
	return s.client.Call(ctx, http.MethodPatch, path, body, nil)
}

func openThread(
	ctx context.Context,
	s *HarnessSession,
	subject RerunSubject,
	space string,
	keys *causeKeys,
) (
	err error,
) {
	thread, err := s.ownedThread(ctx, subject, space, keys.thread)
	if err != nil {
		return err
	}
	stream, err := s.OpenStream(ctx)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, stream.Close()) }()
	if err = stream.Subscribe(fmt.Sprintf(chatScopeFormat, thread)); err != nil {
		return err
	}
	return stream.AwaitFrame(ctx)
}
