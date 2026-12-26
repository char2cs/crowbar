package apiclient

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient/apistate/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient/turnstate"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/apiwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/jsonrpcwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient/apistate"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

var ErrSessionLost = errors.New("apidriver: the provider no longer has the session")

const (
	contextMoment = "context"
	leadSeparator = "\n\n"
	textKey       = "text"
)

type session struct {
	spec   *descriptor.Descriptor
	mem    apistate.Memory
	turn   turnstate.Turn
	steps  *stepper
	origin apiwire.Origin
}

func (s *session) establish(
	ctx context.Context,
	canonical string,
	values map[string]string,
) (
	map[string]string,
	error,
) {
	event, declared := s.spec.Events[canonical]
	if !declared {
		return nil, fmt.Errorf("apidriver: %s does not declare event %q", s.spec.ID, canonical)
	}
	if out, already := s.mem.Established(values); already {
		return out, nil
	}
	s.mem.RecordBirth(values)
	s.turn.Begin(canonical)
	return s.enter(ctx, event, values)
}

func (s *session) originate() func(string) {
	if s.origin == nil {
		return func(string) {}
	}
	return s.origin()
}

func (s *session) enter(
	ctx context.Context,
	event descriptor.EventSpec,
	values map[string]string,
) (
	map[string]string,
	error,
) {
	out := frame.CloneValues(values)
	resuming := out[apistate.SessionKey] != ""
	steps := event.Fresh
	if resuming {
		steps = event.Resume
	}
	settle := s.originate()
	if err := s.steps.run(ctx, steps, out); err != nil {
		settle("")
		if resuming {
			return nil, s.lostError(err, out[apistate.SessionKey])
		}
		return nil, err
	}
	s.mem.MarkEstablished(out[apistate.SessionKey])
	settle(out[apistate.SessionKey])
	if !resuming {
		s.armLead(out)
	}
	return out, nil
}

func (s *session) lostError(
	err error,
	sessionID string,
) error {
	if s.lost(err) {
		return fmt.Errorf("%w: %s: %w", ErrSessionLost, sessionID, err)
	}
	return err
}

func (s *session) lost(err error) bool {
	var callErr *jsonrpcwire.CallError
	refused := s.spec.Session.Refused
	if refused == nil || refused.RPCCode == 0 {
		return false
	}
	if !errors.As(err, &callErr) || callErr.Code != refused.RPCCode {
		return false
	}
	return slices.ContainsFunc(refused.Needles, func(needle string) bool {
		return needle != "" && strings.Contains(callErr.Message, needle)
	})
}

func (s *session) reestablish(
	ctx context.Context,
	event descriptor.EventSpec,
	values map[string]string,
	sessionID string,
) (
	map[string]string,
	error,
) {
	settle := s.originate()
	out := s.mem.Reopen(values)
	out[apistate.SessionKey] = sessionID
	if err := s.steps.run(ctx, event.Resume, out); err != nil {
		settle("")
		return nil, fmt.Errorf("apidriver: %s: re-enter session: %w", s.spec.ID, err)
	}
	s.mem.MarkEstablished(out[apistate.SessionKey])
	settle(out[apistate.SessionKey])
	return out, nil
}

func (s *session) recover(
	ctx context.Context,
	event descriptor.EventSpec,
	values map[string]string,
	lostSessionID string,
) (
	map[string]string,
	error,
) {
	if lostSessionID == "" || len(event.Resume) == 0 {
		return nil, fmt.Errorf("%w: %s: no declared resume path", ErrSessionLost, lostSessionID)
	}
	out, err := s.reestablish(ctx, event, values, lostSessionID)
	if err != nil {
		return nil, s.lostError(err, lostSessionID)
	}
	return out, s.steps.run(ctx, event.Action, out)
}

func (s *session) inject(at string) *descriptor.InjectSpec {
	for index := range s.spec.Inject {
		if s.spec.Inject[index].At == at {
			return &s.spec.Inject[index]
		}
	}
	return nil
}

func (s *session) armLead(values map[string]string) {
	step := s.inject(contextMoment)
	if step == nil || step.PromptLead == "" {
		return
	}
	lead := mapping.Substitute(step.PromptLead, values)
	if strings.TrimSpace(lead) == "" {
		return
	}
	s.turn.ArmLead(lead)
}

func (s *session) leadValues(values map[string]string) (
	led map[string]string,
	lead string,
) {
	lead = s.turn.Lead()
	if lead == "" || values[textKey] == "" {
		return values, ""
	}
	led = maps.Clone(values)
	led[textKey] = lead + leadSeparator + values[textKey]
	return led, lead
}
