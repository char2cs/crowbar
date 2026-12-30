package gitlab

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/hosting/internal/rest"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/port"
)

const projectPath = "projects/:id"

type gitlab struct {
	client rest.Client
}

func New(client rest.Client) port.Forge {
	return &gitlab{client: client}
}

func path(
	format string,
	values ...any,
) string {
	return projectPath + fmt.Sprintf(format, values...)
}

func (g *gitlab) viewer() (
	username string,
	err error,
) {
	found := struct {
		Username string `json:"username"`
	}{}
	if err = g.client.Get("user", &found); err != nil {
		return "", err
	}
	return found.Username, nil
}
