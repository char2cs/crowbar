package carried

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/session"
)

const (
	extensionsPath  = "/v1/extensions"
	permissionsPath = "/v1/permissions"
)

var ErrNotListed = errors.New("carried: extension is not listed")

type Client struct {
	Session *session.Session
}

func (c Client) Listed(
	ctx context.Context,
) (
	listed []Extension,
	err error,
) {
	answer := struct {
		Extensions []Extension `json:"extensions"`
	}{}
	err = c.Session.Send(ctx, http.MethodGet, extensionsPath, nil, &answer)
	return answer.Extensions, err
}

func (c Client) Extension(
	ctx context.Context,
	id string,
) (
	found Extension,
	err error,
) {
	listed, err := c.Listed(ctx)
	if err != nil {
		return found, err
	}
	index := slices.IndexFunc(listed, func(item Extension) bool { return item.ID == id })
	if index < 0 {
		return found, fmt.Errorf("%s: %w", id, ErrNotListed)
	}
	return listed[index], nil
}

func (c Client) States(
	ctx context.Context,
	id string,
) (
	states map[string]string,
	err error,
) {
	grants := []Grant{}
	if err = c.Session.Send(ctx, http.MethodGet, permissionsPath, nil, &grants); err != nil {
		return nil, err
	}
	states = map[string]string{}
	for _, item := range grants {
		if item.Extension == id {
			states[item.Capability] = item.State
		}
	}
	return states, nil
}

func (c Client) Decide(
	ctx context.Context,
	id string,
	verb string,
	reviewed string,
) error {
	body := map[string]string{"reviewed": reviewed}
	return c.Session.Send(ctx, http.MethodPost, extensionsPath+"/"+id+"/"+verb, body, nil)
}

func (c Client) Uninstall(
	ctx context.Context,
	id string,
) error {
	return c.Session.Send(ctx, http.MethodDelete, extensionsPath+"/"+id, nil, nil)
}
