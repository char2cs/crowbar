package apiclient

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient/apistate/frame"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/apiframe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnarg"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient/apistate"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type stepper struct {
	spec *descriptor.Descriptor
	mem  apistate.Memory
	link *link
}

func (s *stepper) run(
	ctx context.Context,
	steps []descriptor.CallStep,
	values map[string]string,
) error {
	for _, step := range steps {
		if err := s.one(ctx, step, values); err != nil {
			return err
		}
	}
	return nil
}

func (s *stepper) one(
	ctx context.Context,
	step descriptor.CallStep,
	values map[string]string,
) error {
	prior := s.mem.Withdraw(step.Capture)
	result, err := s.link.Current().Call(ctx, step.Call, s.payload(step, values))
	if err != nil {
		return fmt.Errorf("apidriver: %s: %s: %w", s.spec.ID, step.Call, err)
	}
	if len(step.Capture) == 0 {
		return nil
	}
	var decoded map[string]any
	if err := json.Unmarshal(result, &decoded); err != nil {
		return fmt.Errorf("apidriver: %s: %s: parse response: %w", s.spec.ID, step.Call, err)
	}
	for field, path := range step.Capture {
		s.capture(decoded, field, path, values, prior[field])
	}
	return nil
}

func (s *stepper) payload(
	step descriptor.CallStep,
	values map[string]string,
) map[string]any {
	literals := s.mem.Literals()
	literals[spawnarg.ServersValue] = struct{}{}
	expand := frame.CloneValues(values)
	expand[frame.CallIDKey] = frame.NewCallID()
	payload, _ := mapping.ExpandTree(step.Send, expand, literals).(map[string]any)
	for _, key := range step.Optional {
		if payload[key] == "" {
			delete(payload, key)
		}
	}
	return payload
}

func (s *stepper) capture(
	decoded map[string]any,
	field string,
	path string,
	values map[string]string,
	prior apiframe.HeldValue,
) {
	text, literal, ok := mapping.Captured(decoded, descriptor.Paths(path))
	if !ok {
		s.mem.Restore(field, prior)
		return
	}
	values[field] = text
	if literal {
		s.mem.StoreLiteral(field, text)
		return
	}
	s.mem.Store(field, text)
}
