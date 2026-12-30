package github

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/hosting/internal/rest"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/port"
)

const repositoryPath = "repos/%s"

type github struct {
	client rest.Client
	slug   string
}

func New(
	client rest.Client,
	slug string,
) port.Forge {
	return &github{client: client, slug: slug}
}

func (g *github) path(
	format string,
	values ...any,
) string {
	return fmt.Sprintf(repositoryPath, g.slug) + fmt.Sprintf(format, values...)
}

func (g *github) viewer() (
	login string,
	err error,
) {
	found := struct {
		Login string `json:"login"`
	}{}
	if err = g.client.Get("user", &found); err != nil {
		return "", err
	}
	return found.Login, nil
}
