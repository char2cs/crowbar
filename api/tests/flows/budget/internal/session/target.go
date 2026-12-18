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
	spacesPath   = "/v1/spaces"
	treePathFmt  = "/v1/spaces/%s/tree"
	slotPath     = "/v1/slots/new-thread.footer"
	spaceName    = "budget"
	gitOwner     = "git"
	modeNew      = "new"
	queryFolder  = "folder"
	queryMode    = "mode"
	querySpace   = "space"
	spaceNameKey = "name"
	spacePathKey = "path"
)

var ErrNoGitFolder = errors.New("budget: the space has no folder owned by git")

type Target struct {
	space  string
	folder string
}

func CreateTarget(
	ctx context.Context,
	open *session,
	repo string,
) (
	made Target,
	err error,
) {
	body, err := json.Marshal(map[string]string{spaceNameKey: spaceName, spacePathKey: repo})
	if err != nil {
		return Target{}, fmt.Errorf("create target: %w", err)
	}
	created, err := open.Call(ctx, binding.Request{Method: http.MethodPost, Path: spacesPath, Body: body})
	if err != nil {
		return Target{}, fmt.Errorf("create target: %w", err)
	}
	var space struct {
		ID string `json:"id"`
	}
	if err = created.Data(&space); err != nil {
		return Target{}, fmt.Errorf("create target: %w", err)
	}
	folder, err := gitFolder(ctx, open, space.ID)
	if err != nil {
		return Target{}, err
	}
	return Target{space: space.ID, folder: folder}, nil
}

func gitFolder(
	ctx context.Context,
	open *session,
	space string,
) (
	folder string,
	err error,
) {
	read, err := open.Call(ctx, binding.Request{Method: http.MethodGet, Path: fmt.Sprintf(treePathFmt, space)})
	if err != nil {
		return "", fmt.Errorf("git folder: %w", err)
	}
	var tree struct {
		Folders []struct {
			ID    string `json:"id"`
			Owner string `json:"owner"`
		} `json:"folders"`
	}
	if err = read.Data(&tree); err != nil {
		return "", fmt.Errorf("git folder: %w", err)
	}
	for _, candidate := range tree.Folders {
		if candidate.Owner == gitOwner {
			return candidate.ID, nil
		}
	}
	return "", fmt.Errorf("git folder: space %s: %w", space, ErrNoGitFolder)
}

func (t Target) FooterRequest() binding.Request {
	return binding.Request{
		Method: http.MethodGet,
		Path:   slotPath,
		Query:  url.Values{querySpace: {t.space}, queryFolder: {t.folder}, queryMode: {modeNew}},
	}
}
