package gitlab

import (
	"fmt"
	"net/url"

	"github.com/char2cs/crowbar/extensions/git/internal/hosting/internal/rest"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/port"
)

const projectPath = "projects/"

type gitlab struct {
	client  rest.Client
	project string
}

func New(
	client rest.Client,
	slug string,
) port.Forge {
	return &gitlab{client: client, project: projectPath + url.PathEscape(slug)}
}

func (g *gitlab) path(
	format string,
	values ...any,
) string {
	return g.project + fmt.Sprintf(format, values...)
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
