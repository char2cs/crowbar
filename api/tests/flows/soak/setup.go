package soak

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine/stage"
)

const (
	spaceDirName = "soak-space"
	repoDirName  = "soak-repo"
	gitOwner     = "git"
)

func Prepare(
	ctx context.Context,
	config Config,
	flow Flow,
) (
	targets Targets,
	err error,
) {
	dir := filepath.Join(config.Workdir, spaceDirName)
	if err = stage.CopyFixture(config.Fixture, dir); err != nil {
		return Targets{}, fmt.Errorf("prepare: %w", err)
	}
	if targets.Space, err = createSpace(ctx, flow.Caller, dir); err != nil {
		return Targets{}, err
	}
	repo, err := stage.BuildRepo(ctx, filepath.Join(config.Workdir, repoDirName), stage.RepoSpec{Commits: 1})
	if err != nil {
		return Targets{}, fmt.Errorf("prepare: %w", err)
	}
	if targets.RepoSpace, err = createSpace(ctx, flow.Caller, repo.Path); err != nil {
		return Targets{}, err
	}
	if err = addRepo(ctx, flow.Caller, targets.RepoSpace, repo.Path); err != nil {
		return Targets{}, err
	}
	if targets.GitFolder, err = gitFolder(ctx, flow, targets.RepoSpace); err != nil {
		return Targets{}, err
	}
	return targets, nil
}

func createSpace(
	ctx context.Context,
	caller Caller,
	path string,
) (
	id string,
	err error,
) {
	created, err := caller.Call(ctx, "space.create", map[string]any{"name": uuid.NewString(), "path": path})
	if err != nil {
		return "", fmt.Errorf("prepare: %w", err)
	}
	var space struct {
		ID string `json:"id"`
	}
	if err = created.Data(&space); err != nil {
		return "", fmt.Errorf("prepare: %w", err)
	}
	return space.ID, nil
}

func addRepo(
	ctx context.Context,
	caller Caller,
	space string,
	path string,
) error {
	values := map[string]any{"path": path, "name": "app"}
	args := map[string]any{"actionId": "git.add-repo", "origin": "user", "spaceId": space, "values": values}
	if _, err := caller.Call(ctx, "git.action", args); err != nil {
		return fmt.Errorf("prepare: %w", err)
	}
	return nil
}

func gitFolder(
	ctx context.Context,
	flow Flow,
	space string,
) (
	folder string,
	err error,
) {
	found := func(response client.Response) bool {
		folder = gitFolderOf(response)
		return folder != ""
	}
	if err = until(ctx, flow, "home.folder.list", map[string]any{"projectId": space}, found); err != nil {
		return "", fmt.Errorf("prepare: git folder of %s: %w", space, err)
	}
	return folder, nil
}

func gitFolderOf(
	response client.Response,
) (
	folder string,
) {
	var tree struct {
		Folders []struct {
			ID    string `json:"id"`
			Owner string `json:"owner"`
		} `json:"folders"`
	}
	if response.Data(&tree) != nil {
		return ""
	}
	for _, candidate := range tree.Folders {
		if candidate.Owner == gitOwner {
			folder = candidate.ID
		}
	}
	return folder
}
