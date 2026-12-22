package session

import (
	"context"
	"fmt"
	"net/http"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
)

const (
	treePathFmt = "/v1/spaces/%s/tree"
	gitOwner    = "git"
	stateReady  = "ready"
)

type Tree struct {
	Folders []struct {
		ID        string `json:"id"`
		Owner     string `json:"owner"`
		ParentID  string `json:"parentId"`
		ForThread string `json:"forThread"`
		Path      string `json:"path"`
		State     struct {
			Kind string `json:"kind"`
		} `json:"state"`
	} `json:"folders"`
	Threads []struct {
		Thread string `json:"thread"`
	} `json:"threads"`
}

func TreeRequest(
	space string,
) binding.Request {
	return binding.Request{Method: http.MethodGet, Path: fmt.Sprintf(treePathFmt, space)}
}

func ReadTree(
	ctx context.Context,
	open Session,
	space string,
) (
	tree Tree,
	err error,
) {
	read, err := open.Call(ctx, TreeRequest(space))
	if err != nil {
		return Tree{}, fmt.Errorf("read tree: %w", err)
	}
	if err = read.Data(&tree); err != nil {
		return Tree{}, fmt.Errorf("read tree: %w", err)
	}
	return tree, nil
}

func (t Tree) Rows() int {
	return len(t.Folders) + len(t.Threads)
}

func (t Tree) Repository() (
	id string,
	found bool,
) {
	for _, folder := range t.Folders {
		top := folder.Owner == gitOwner && folder.ParentID == ""
		if top {
			return folder.ID, true
		}
	}
	return "", false
}

func (t Tree) WorktreeOf(
	thread string,
) (
	folder string,
	path string,
	found bool,
) {
	for _, held := range t.Folders {
		ready := held.State.Kind == stateReady && held.Path != ""
		if held.ForThread == thread && ready {
			return held.ID, held.Path, true
		}
	}
	return "", "", false
}
