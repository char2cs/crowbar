package extkit

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
)

const (
	spacesPath  = "/v1/spaces"
	spaceDirTag = "space-"
	nameKey     = "name"
	pathKey     = "path"
)

func (s *HarnessSession) createSpace(
	ctx context.Context,
) (
	space string,
	err error,
) {
	dir, err := os.MkdirTemp(s.home.Root, spaceDirTag+"*")
	if err != nil {
		return "", fmt.Errorf("create space: %w", err)
	}
	body := map[string]string{nameKey: filepath.Base(dir), pathKey: dir}
	var created struct {
		ID string `json:"id"`
	}
	if err = s.client.Call(ctx, http.MethodPost, spacesPath, body, &created); err != nil {
		return "", fmt.Errorf("create space: %w", err)
	}
	return created.ID, nil
}

func (s *HarnessSession) seedSpace(
	ctx context.Context,
	subject RerunSubject,
) (
	space string,
	err error,
) {
	space, err = s.createSpace(ctx)
	if err != nil {
		return "", err
	}
	for _, seed := range subject.Seed {
		seed.SpaceID = space
		if _, err = s.Act(ctx, subject.ID, seed); err != nil {
			return "", fmt.Errorf("seed space %s: %w", space, err)
		}
	}
	return space, nil
}

func (s *HarnessSession) ensureOn(
	ctx context.Context,
	subject RerunSubject,
) error {
	held, err := s.List(ctx)
	if err != nil {
		return fmt.Errorf("ensure on %s: %w", subject.ID, err)
	}
	listed := slices.ContainsFunc(held, func(entry HarnessInstalled) bool { return entry.ID == subject.ID })
	if !listed {
		if _, err = s.Install(ctx, subject.Package); err != nil {
			return fmt.Errorf("ensure on %s: %w", subject.ID, err)
		}
	}
	if err = s.Enable(ctx, subject.ID); err != nil {
		return fmt.Errorf("ensure on %s: %w", subject.ID, err)
	}
	return nil
}

func (s *HarnessSession) actionFor(
	ctx context.Context,
	subject RerunSubject,
	id string,
	space string,
) (
	action HarnessAction,
	err error,
) {
	tree, err := s.tree(ctx, space)
	if err != nil {
		return HarnessAction{}, err
	}
	folder, thread := tree.firstOwned(subject.ID)
	return HarnessAction{
		ID:       id,
		Values:   subject.Inputs[id],
		Origin:   OriginUser,
		SpaceID:  space,
		FolderID: folder,
		ThreadID: thread,
	}, nil
}
