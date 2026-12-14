package extkit

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

const (
	permissionsPath    = "/v1/permissions"
	grantSeparator     = ":"
	grantApproved      = "approved"
	grantNeedsApproval = "needs-approval"
	needsApprovalText  = "needs approval"
)

var (
	ErrGrantUnknown  = errors.New("extkit: the engine lists no such grant for the extension")
	ErrGrantState    = errors.New("extkit: the grant is not in the state the case expects")
	ErrStillCallable = errors.New("extkit: a call succeeded without its approved grant")
	ErrNoClearResult = errors.New("extkit: a call without its grant did not fail with needs approval")
)

func (s *HarnessSession) Approvals(
	ctx context.Context,
	subject RerunSubject,
	grant string,
	probe HarnessAction,
) (
	err error,
) {
	if err = s.ensureOn(ctx, subject); err != nil {
		return fmt.Errorf("approvals: %w", err)
	}
	if err = s.callWhileApproved(ctx, subject.ID, grant, probe); err != nil {
		return fmt.Errorf("approvals: approved: %w", err)
	}
	if err = s.revoke(ctx, subject.ID, grant); err != nil {
		return fmt.Errorf("approvals: %w", err)
	}
	if err = s.denyWhileRevoked(ctx, subject.ID, grant, probe); err != nil {
		return fmt.Errorf("approvals: revoked: %w", err)
	}
	if err = s.approve(ctx, subject.ID, grant); err != nil {
		return fmt.Errorf("approvals: %w", err)
	}
	if err = s.callWhileApproved(ctx, subject.ID, grant, probe); err != nil {
		return fmt.Errorf("approvals: approved again: %w", err)
	}
	return nil
}

func (s *HarnessSession) callWhileApproved(
	ctx context.Context,
	extension string,
	grant string,
	probe HarnessAction,
) error {
	if err := s.requireGrantState(ctx, extension, grant, grantApproved); err != nil {
		return err
	}
	if _, err := s.Act(ctx, extension, probe); err != nil {
		return err
	}
	return nil
}

func (s *HarnessSession) denyWhileRevoked(
	ctx context.Context,
	extension string,
	grant string,
	probe HarnessAction,
) (
	err error,
) {
	if err = s.requireGrantState(ctx, extension, grant, grantNeedsApproval); err != nil {
		return err
	}
	_, err = s.Act(ctx, extension, probe)
	if err == nil {
		return ErrStillCallable
	}
	var refused *HarnessCallError
	forbidden := errors.As(err, &refused) && refused.Status == http.StatusForbidden
	if !forbidden || !strings.Contains(refused.Message, needsApprovalText) {
		return errors.Join(ErrNoClearResult, err)
	}
	return nil
}

func (s *HarnessSession) requireGrantState(
	ctx context.Context,
	extension string,
	grant string,
	want string,
) error {
	var listed []struct {
		Extension  string `json:"extension"`
		Capability string `json:"capability"`
		State      string `json:"state"`
	}
	if err := s.client.Call(ctx, http.MethodGet, permissionsPath, nil, &listed); err != nil {
		return fmt.Errorf("list permissions: %w", err)
	}
	for _, view := range listed {
		if view.Extension != extension || view.Capability != grant {
			continue
		}
		if view.State != want {
			return fmt.Errorf("%s%s%s is %s, want %s: %w", extension, grantSeparator, grant, view.State, want, ErrGrantState)
		}
		return nil
	}
	return fmt.Errorf("%s%s%s: %w", extension, grantSeparator, grant, ErrGrantUnknown)
}

func (s *HarnessSession) revoke(
	ctx context.Context,
	extension string,
	grant string,
) error {
	path := permissionsPath + "/" + extension + grantSeparator + grant
	if err := s.client.Call(ctx, http.MethodDelete, path, nil, nil); err != nil {
		return fmt.Errorf("revoke %s%s%s: %w", extension, grantSeparator, grant, err)
	}
	return nil
}

func (s *HarnessSession) approve(
	ctx context.Context,
	extension string,
	grant string,
) error {
	body := map[string]string{"extension": extension, "grant": grant}
	if err := s.client.Call(ctx, http.MethodPost, permissionsPath, body, nil); err != nil {
		return fmt.Errorf("approve %s%s%s: %w", extension, grantSeparator, grant, err)
	}
	return nil
}
