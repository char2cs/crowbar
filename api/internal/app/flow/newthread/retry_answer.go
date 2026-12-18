package newthread

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
	"github.com/char2cs/crowbar/api/internal/domain"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func (r *retryRun) answer(
	ctx context.Context,
	ext domain.ExtensionID,
) (
	entry CreateFooter,
	err error,
) {
	at := slices.IndexFunc(r.req.Footer, func(held CreateFooter) bool { return held.Ext == ext })
	if at >= 0 {
		return r.req.Footer[at], nil
	}
	entry, err = r.driver.puller.Entry(ctx, PullInput{Ext: ext, Space: r.req.Space, Folder: r.req.Folder})
	if err != nil {
		return CreateFooter{}, fmt.Errorf("newthread: retry %s: %w", r.req.ID, err)
	}
	r.req.Footer = append(slices.Clone(r.req.Footer), entry)
	if err := r.store(ctx); err != nil {
		return CreateFooter{}, err
	}
	return entry, nil
}

func (r *retryRun) store(
	ctx context.Context,
) error {
	intent, err := json.Marshal(r.req)
	if err != nil {
		return fmt.Errorf("newthread: retry %s: intent: %w", r.req.ID, err)
	}
	stored := fact.Intent{
		Origin:        r.op.Origin,
		Action:        &domainoperation.Action{ID: domainoperation.ThreadCreate.String(), Target: r.req.ID, Values: intent},
		Consent:       r.op.Consent,
		ResumeConsent: r.op.ResumeConsent,
	}
	if err := r.driver.intents.Store(ctx, r.req.ID, stored); err != nil {
		return fmt.Errorf("newthread: retry %s: store intent: %w", r.req.ID, err)
	}
	return nil
}
