package session

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
)

const (
	threadsPathFmt = "/v1/spaces/%s/threads"
	providerID     = "claude"
	newThreadExt   = "git"
	newThread      = "git.new-thread"
	whereHere      = "this-worktree"
	whereNewBranch = "new-branch"
)

type Thread struct {
	ID     string
	Folder string
	Prompt string
	Branch string
}

func (t Thread) Request(
	space string,
) (
	request binding.Request,
	err error,
) {
	values := map[string]string{"where": whereHere}
	if t.Branch != "" {
		values = map[string]string{"where": whereNewBranch, "name": t.Branch}
	}
	body, err := json.Marshal(map[string]any{
		"id":       t.ID,
		"folder":   t.Folder,
		"provider": providerID,
		"prompt":   t.Prompt,
		"footers":  []any{map[string]any{"ext": newThreadExt, "submit": newThread, "values": values}},
	})
	if err != nil {
		return binding.Request{}, fmt.Errorf("thread request: %w", err)
	}
	return binding.Request{Method: http.MethodPost, Path: fmt.Sprintf(threadsPathFmt, space), Body: body}, nil
}
