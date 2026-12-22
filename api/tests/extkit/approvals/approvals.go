package approvals

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/char2cs/crowbar/api/tests/extkit/lifecycle"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/session/client"
	"github.com/char2cs/crowbar/api/tests/extkit/subject"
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

func Approvals(
	ctx context.Context,
	s *session.Session,
	subj subject.Subject,
	grant string,
	probe session.Action,
) (
	err error,
) {
	if err = lifecycle.EnsureOn(ctx, s, subj); err != nil {
		return fmt.Errorf("approvals: %w", err)
	}
	if err = callWhileApproved(ctx, s, subj.ID, grant, probe); err != nil {
		return fmt.Errorf("approvals: approved: %w", err)
	}
	if err = revoke(ctx, s, subj.ID, grant); err != nil {
		return fmt.Errorf("approvals: %w", err)
	}
	if err = denyWhileRevoked(ctx, s, subj.ID, grant, probe); err != nil {
		return fmt.Errorf("approvals: revoked: %w", err)
	}
	if err = approve(ctx, s, subj.ID, grant); err != nil {
		return fmt.Errorf("approvals: %w", err)
	}
	if err = callWhileApproved(ctx, s, subj.ID, grant, probe); err != nil {
		return fmt.Errorf("approvals: approved again: %w", err)
	}
	return nil
}

func callWhileApproved(
	ctx context.Context,
	s *session.Session,
	extension string,
	grant string,
	probe session.Action,
) error {
	if err := requireGrantState(ctx, s, extension, grant, grantApproved); err != nil {
		return err
	}
	if _, err := s.Act(ctx, extension, probe); err != nil {
		return err
	}
	return nil
}

func denyWhileRevoked(
	ctx context.Context,
	s *session.Session,
	extension string,
	grant string,
	probe session.Action,
) (
	err error,
) {
	if err = requireGrantState(ctx, s, extension, grant, grantNeedsApproval); err != nil {
		return err
	}
	_, err = s.Act(ctx, extension, probe)
	if err == nil {
		return ErrStillCallable
	}
	var refused *client.CallError
	forbidden := errors.As(err, &refused) && refused.Status == http.StatusForbidden
	if !forbidden || !strings.Contains(refused.Message, needsApprovalText) {
		return errors.Join(ErrNoClearResult, err)
	}
	return nil
}

func requireGrantState(
	ctx context.Context,
	s *session.Session,
	extension string,
	grant string,
	want string,
) error {
	var listed []struct {
		Extension  string `json:"extension"`
		Capability string `json:"capability"`
		State      string `json:"state"`
	}
	if err := s.Client().Call(ctx, http.MethodGet, permissionsPath, nil, &listed); err != nil {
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

func revoke(
	ctx context.Context,
	s *session.Session,
	extension string,
	grant string,
) error {
	path := permissionsPath + "/" + extension + grantSeparator + grant
	if err := s.Client().Call(ctx, http.MethodDelete, path, nil, nil); err != nil {
		return fmt.Errorf("revoke %s%s%s: %w", extension, grantSeparator, grant, err)
	}
	return nil
}

func approve(
	ctx context.Context,
	s *session.Session,
	extension string,
	grant string,
) error {
	body := map[string]string{"extension": extension, "grant": grant}
	if err := s.Client().Call(ctx, http.MethodPost, permissionsPath, body, nil); err != nil {
		return fmt.Errorf("approve %s%s%s: %w", extension, grantSeparator, grant, err)
	}
	return nil
}
