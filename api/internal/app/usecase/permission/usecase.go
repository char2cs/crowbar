package permission

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/model/settingsview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type usecase struct {
	grants  Grants
	records Records
	clock   Clock
}

func (u *usecase) List(
	ctx context.Context,
) (
	views []settingsview.GrantView,
	err error,
) {
	held, err := u.records.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("permission: list: %w", err)
	}
	views = make([]settingsview.GrantView, 0, len(held))
	for _, record := range held {
		grants, err := u.grants.Grants(ctx, record.ID)
		if err != nil {
			return nil, fmt.Errorf("permission: list %s: %w", record.ID, err)
		}
		for _, grant := range grants {
			views = append(views, viewOf(grant))
		}
	}
	return views, nil
}

func (u *usecase) Approve(
	ctx context.Context,
	grantID string,
	client string,
) error {
	decision, err := u.decision(client)
	if err != nil {
		return err
	}
	return u.grants.Approve(ctx, grantID, decision)
}

func (u *usecase) Revoke(
	ctx context.Context,
	grantID string,
	client string,
) error {
	decision, err := u.decision(client)
	if err != nil {
		return err
	}
	return u.grants.Revoke(ctx, grantID, decision)
}

func (u *usecase) decision(
	client string,
) (
	decision registry.Decision,
	err error,
) {
	if client == "" {
		return decision, ErrClientRequired
	}
	return registry.Decision{Client: client, At: u.clock.Now()}, nil
}

const (
	stateRevoked       = "revoked"
	stateNeedsApproval = "needs-approval"
)

func viewOf(
	grant registry.Grant,
) settingsview.GrantView {
	return settingsview.GrantView{
		Extension:  grant.Extension.String(),
		Capability: string(grant.Capability),
		State:      stateOf(grant),
		Basis:      string(grant.Basis),
		Client:     grant.Decision.Client,
		DecidedAt:  grant.Decision.At,
	}
}

func stateOf(
	grant registry.Grant,
) string {
	if string(grant.State) == stateRevoked {
		return stateNeedsApproval
	}
	return string(grant.State)
}
