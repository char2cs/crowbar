package variant

import (
	"context"
	"errors"
	"fmt"
)

const (
	spaceListAction  = "space.list"
	folderListAction = "home.folder.list"
	threadListAction = "home.thread.list"
	threadGetAction  = "thread.get"
	projectArg       = "projectId"
	threadArg        = "id"
	identityKey      = "id"
	offsetsField     = "offsets"
)

var ErrEmptyTree = errors.New("variant: the tree has no space to compare while the extension is off")

var ErrTreeChanged = errors.New("variant: the tree differs from the tree before the extension went off")

func readTree(
	ctx context.Context,
	session Session,
) (
	tree []spaceTree,
	err error,
) {
	spaces, err := fetch(ctx, session, spaceListAction, nil)
	if err != nil {
		return nil, err
	}
	for _, id := range identities(spaces) {
		space, spaceErr := readSpace(ctx, session, id)
		if spaceErr != nil {
			return nil, spaceErr
		}
		tree = append(tree, space)
	}
	return tree, nil
}

func readSpace(
	ctx context.Context,
	session Session,
	id string,
) (
	space spaceTree,
	err error,
) {
	args := map[string]any{projectArg: id}
	space.ID = id
	if space.Folders, err = fetch(ctx, session, folderListAction, args); err != nil {
		return spaceTree{}, err
	}
	withoutOffsets(space.Folders)
	if space.Threads, err = fetch(ctx, session, threadListAction, args); err != nil {
		return spaceTree{}, err
	}
	return space, nil
}

func requireSameTree(
	ctx context.Context,
	session Session,
	want []spaceTree,
) error {
	got, err := readTree(ctx, session)
	if err != nil {
		return err
	}
	if !sameValue(got, want) {
		return fmt.Errorf("compare tree: %w", ErrTreeChanged)
	}
	return nil
}

func openThreads(
	ctx context.Context,
	session Session,
	tree []spaceTree,
) error {
	for _, space := range tree {
		if err := openSpaceThreads(ctx, session, space); err != nil {
			return err
		}
	}
	return nil
}

func openSpaceThreads(
	ctx context.Context,
	session Session,
	space spaceTree,
) error {
	for _, id := range identities(space.Threads) {
		args := map[string]any{projectArg: space.ID, threadArg: id}
		if _, err := fetch(ctx, session, threadGetAction, args); err != nil {
			return err
		}
	}
	return nil
}

func fetch(
	ctx context.Context,
	session Session,
	action string,
	args map[string]any,
) (
	data any,
	err error,
) {
	request, err := session.Resolver.Resolve(session.Version, action, args)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", action, err)
	}
	response, err := session.Link.Do(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", action, err)
	}
	if err = expectResponse(response, nil); err != nil {
		return nil, fmt.Errorf("%s: %w", action, err)
	}
	if data, err = responseData(response); err != nil {
		return nil, fmt.Errorf("%s: %w", action, err)
	}
	return data, nil
}

func identities(
	list any,
) (
	ids []string,
) {
	items, isList := list.([]any)
	if !isList {
		return nil
	}
	for _, item := range items {
		if id, found := child(item, identityKey); found {
			ids = append(ids, fmt.Sprint(id))
		}
	}
	return ids
}

func withoutOffsets(
	listing any,
) {
	if fields, isObject := listing.(map[string]any); isObject {
		delete(fields, offsetsField)
	}
}
