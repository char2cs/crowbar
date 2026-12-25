package space

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/tree"
)

const (
	Dir         = "/v1/spaces"
	spaceDirTag = "space-"
	NameKey     = "name"
	PathKey     = "path"
	IdKey       = "id"
)

func rebindFolder(
	bound map[string]string,
	layout tree.Tree,
	owner string,
) {
	folder, thread := layout.FirstOwned(owner)
	delete(bound, tokenFolderID)
	delete(bound, tokenFolderTid)
	if folder != "" {
		bound[tokenFolderID] = folder
	}
	if thread != "" {
		bound[tokenFolderTid] = thread
	}
}

func CreateSpace(
	ctx context.Context,
	s *session.Session,
) (
	spaceID string,
	err error,
) {
	spaceID, _, err = openSpaceDir(ctx, s)
	return spaceID, err
}

func openSpaceDir(
	ctx context.Context,
	s *session.Session,
) (
	spaceID string,
	root string,
	err error,
) {
	root, err = os.MkdirTemp(s.Home().Root, spaceDirTag+"*")
	if err != nil {
		return "", "", fmt.Errorf("create space: %w", err)
	}
	body := map[string]string{NameKey: filepath.Base(root), PathKey: root}
	var created struct {
		ID string `json:"id"`
	}
	if err = s.Client().Call(ctx, http.MethodPost, Dir, body, &created); err != nil {
		return "", "", fmt.Errorf("create space: %w", err)
	}
	return created.ID, root, nil
}

func pendThreads(
	ctx context.Context,
	s *session.Session,
	spaceID string,
	prompts []string,
) (
	last string,
	err error,
) {
	for _, prompt := range prompts {
		body := ThreadBody(uuid.NewString(), "", prompt)
		var created struct {
			ID string `json:"id"`
		}
		if err = s.Client().Call(ctx, http.MethodPost, fmt.Sprintf(ThreadsPathFormat, spaceID), body, &created); err != nil {
			return "", fmt.Errorf("pend thread in %s: %w", spaceID, err)
		}
		last = created.ID
	}
	return last, nil
}

func SeedSpace(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
) (
	spaceID string,
	err error,
) {
	spaceID, _, err = SeedBound(ctx, s, subj)
	return spaceID, err
}

func SeedBound(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
) (
	spaceID string,
	bound map[string]string,
	err error,
) {
	spaceID, root, err := openSpaceDir(ctx, s)
	if err != nil {
		return "", nil, err
	}
	if err = createRepos(ctx, root, subj.Repos); err != nil {
		return "", nil, fmt.Errorf("seed space %s: %w", spaceID, err)
	}
	bound = map[string]string{tokenSpaceID: spaceID, tokenSpaceRoot: root}
	thread, err := pendThreads(ctx, s, spaceID, subj.Pending)
	if err != nil {
		return "", nil, err
	}
	if thread != "" {
		bound[tokenThreadID] = thread
	}
	if err = SeedAll(ctx, s, subj.ID, spaceID, subj.Seed, bound); err != nil {
		return "", nil, err
	}
	return spaceID, bound, nil
}

func SeedAll(
	ctx context.Context,
	s *session.Session,
	extension string,
	spaceID string,
	seeds []session.Action,
	bound map[string]string,
) (
	err error,
) {
	for _, seed := range seeds {
		seed.SpaceID = spaceID
		if seed, err = resolveSeed(seed, bound); err != nil {
			return fmt.Errorf("seed space %s: %w", spaceID, err)
		}
		if err = seedOne(ctx, s, extension, seed, bound); err != nil {
			return fmt.Errorf("seed space %s: %w", spaceID, err)
		}
	}
	return nil
}

func seedOne(
	ctx context.Context,
	s *session.Session,
	extension string,
	seed session.Action,
	bound map[string]string,
) (
	err error,
) {
	if seed.Footer {
		return seedFooter(ctx, s, extension, seed, bound)
	}
	if _, err = s.Act(ctx, extension, seed); err != nil {
		return err
	}
	layout, err := tree.Read(ctx, s, seed.SpaceID)
	if err != nil {
		return err
	}
	rebindFolder(bound, layout, extension)
	return nil
}

func seedFooter(
	ctx context.Context,
	s *session.Session,
	extension string,
	seed session.Action,
	bound map[string]string,
) (
	err error,
) {
	thread := uuid.NewString()
	body := map[string]any{
		IdKey:      thread,
		surfaceKey: surfaceChat,
		footersKey: []footerSubmit{{Ext: extension, Submit: seed.ID, Values: seed.Values}},
	}
	if seed.FolderID != "" {
		body[folderKey] = seed.FolderID
	}
	path := fmt.Sprintf(ThreadsPathFormat, seed.SpaceID)
	if err = s.Client().Call(ctx, http.MethodPost, path, body, nil); err != nil {
		return fmt.Errorf("submit %s of %s: %w", seed.ID, extension, err)
	}
	if err = tree.ThreadPlaced(ctx, s, seed.SpaceID, thread); err != nil {
		return err
	}
	layout, err := tree.Settled(ctx, s, seed.SpaceID)
	if err != nil {
		return err
	}
	rebindFolder(bound, layout, extension)
	bound[tokenFolderTid] = thread
	for _, placement := range layout.Threads {
		if placement.Thread == thread {
			bound[tokenFolderID] = placement.Folder
			bound[tokenFootered] = placement.Folder
		}
	}
	return nil
}
