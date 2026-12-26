package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
)

const (
	spacesPath    = "/v1/spaces"
	gitActionPath = "/v1/ext/git/action"
	slotPath      = "/v1/slots/new-thread.footer"
	addRepo       = "git.add-repo"
	spaceName     = "budget"
	modeNew       = "new"
)

var ErrNoGitFolder = errors.New("budget: the space has no folder owned by git")

type Target struct {
	Space      string
	Folder     string
	Repository string
}

func CreateTarget(
	ctx context.Context,
	open Session,
	repo string,
) (
	made Target,
	err error,
) {
	space, err := createSpace(ctx, open, repo)
	if err != nil {
		return Target{}, fmt.Errorf("create target: %w", err)
	}
	body, err := json.Marshal(map[string]any{
		"id":      addRepo,
		"origin":  "user",
		"spaceId": space,
		"values":  map[string]string{"path": repo, "name": spaceName},
	})
	if err != nil {
		return Target{}, fmt.Errorf("create target: %w", err)
	}
	if _, err = open.Call(ctx, binding.Request{Method: http.MethodPost, Path: gitActionPath, Body: body}); err != nil {
		return Target{}, fmt.Errorf("create target: %w", err)
	}
	tree, err := ReadTree(ctx, open, space)
	if err != nil {
		return Target{}, fmt.Errorf("create target: %w", err)
	}
	folder, found := tree.Repository()
	if !found {
		return Target{}, fmt.Errorf("create target: space %s: %w", space, ErrNoGitFolder)
	}
	return Target{Space: space, Folder: folder, Repository: repo}, nil
}

func createSpace(
	ctx context.Context,
	open Session,
	repo string,
) (
	id string,
	err error,
) {
	body, err := json.Marshal(map[string]string{"name": spaceName, "path": repo})
	if err != nil {
		return "", err
	}
	created, err := open.Call(ctx, binding.Request{Method: http.MethodPost, Path: spacesPath, Body: body})
	if err != nil {
		return "", err
	}
	var space struct {
		ID string `json:"id"`
	}
	if err = created.Data(&space); err != nil {
		return "", err
	}
	return space.ID, nil
}

func (t Target) FooterRequest() binding.Request {
	return binding.Request{
		Method: http.MethodGet,
		Path:   slotPath,
		Query:  url.Values{"space": {t.Space}, "folder": {t.Folder}, "mode": {modeNew}},
	}
}
