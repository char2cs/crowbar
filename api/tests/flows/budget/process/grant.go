package process

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/session"
)

const (
	permissionsPath = "/v1/permissions"
	enablePathFmt   = "/v1/extensions/%s/enable"
	needsApproval   = "needs-approval"
	bundledID       = "git"
)

type grant struct {
	Extension  string `json:"extension"`
	Capability string `json:"capability"`
	State      string `json:"state"`
}

func enableAll(
	ctx context.Context,
	open session.Session,
) error {
	if err := approveAll(ctx, open); err != nil {
		return fmt.Errorf("approve grants: %w", err)
	}
	list, err := listed(ctx, open)
	if err != nil {
		return err
	}
	for _, held := range list.Extensions {
		settled := held.ID == bundledID || held.Desired == enabledState
		if settled {
			continue
		}
		if err = enable(ctx, open, held.ID); err != nil {
			return err
		}
	}
	return nil
}

func enable(
	ctx context.Context,
	open session.Session,
	id string,
) error {
	path := fmt.Sprintf(enablePathFmt, id)
	if _, err := open.Call(ctx, binding.Request{Method: http.MethodPost, Path: path}); err != nil {
		return fmt.Errorf("enable %s: %w", id, err)
	}
	return nil
}

func approveAll(
	ctx context.Context,
	open session.Session,
) error {
	read, err := open.Call(ctx, binding.Request{Method: http.MethodGet, Path: permissionsPath})
	if err != nil {
		return err
	}
	var held []grant
	if err = read.Data(&held); err != nil {
		return err
	}
	for _, asked := range held {
		if asked.State != needsApproval {
			continue
		}
		if err = asked.approve(ctx, open); err != nil {
			return err
		}
	}
	return nil
}

func (g grant) approve(
	ctx context.Context,
	open session.Session,
) error {
	body, err := json.Marshal(map[string]string{"extension": g.Extension, "grant": g.Capability})
	if err != nil {
		return err
	}
	if _, err = open.Call(ctx, binding.Request{Method: http.MethodPost, Path: permissionsPath, Body: body}); err != nil {
		return fmt.Errorf("approve %s %s: %w", g.Extension, g.Capability, err)
	}
	return nil
}
