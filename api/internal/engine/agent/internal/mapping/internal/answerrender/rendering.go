package answerrender

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/payload"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const maxAnswerBytes = 256 << 10

type rendering struct {
	descriptor  *descriptor.Descriptor
	reader      payload.Payload[descriptor.Expr]
	suggestions func(canonical string, decoded map[string]any) []any
}

func NewRenderer(
	d *descriptor.Descriptor,
	resolve payload.Resolver[descriptor.Expr],
	suggestions func(canonical string, decoded map[string]any) []any,
) Renderer {
	service := &rendering{
		descriptor:  d,
		reader:      payload.Payload[descriptor.Expr]{Resolve: resolve},
		suggestions: suggestions,
	}
	return Renderer{Answerer: service, Denier: service}
}

func (r *rendering) AnswerCapability(canonical string) (
	answer.Capability,
	bool,
) {
	if r.descriptor == nil {
		return answer.Capability{}, false
	}
	event, ok := r.descriptor.AnswerFor(canonical)
	if !ok {
		return answer.Capability{}, false
	}
	keys := expressibleKeys(event.Responses)
	if len(keys) == 0 {
		return answer.Capability{}, false
	}
	return answer.Capability{
		Wait: time.Duration(event.TimeoutSeconds) * time.Second,
		Keys: keys,
	}, true
}

func (r *rendering) RenderAnswer(
	canonical string,
	raw []byte,
	decision answer.Decision,
) (
	[]byte,
	error,
) {
	if r.descriptor == nil {
		return nil, ErrNotAnswerable
	}
	event, ok := r.descriptor.AnswerFor(canonical)
	if !ok {
		return nil, fmt.Errorf("%w: %q on %q", ErrNotAnswerable, canonical, r.descriptor.ID)
	}
	template := event.Responses[decision.Key]
	if strings.TrimSpace(template) == "" {
		return nil, fmt.Errorf("%w: %q on %q", ErrUnsupportedDecision, decision.Key, r.descriptor.ID)
	}
	rendered := r.replacer(event, canonical, raw, decision).Replace(template)
	return r.checked(rendered)
}

func (r *rendering) EndsAtAction() bool {
	return r.descriptor.Events[descriptor.HookMessageDelta].EndsAtAction
}

func (r *rendering) checked(rendered string) (
	[]byte,
	error,
) {
	if len(rendered) > maxAnswerBytes {
		return nil, fmt.Errorf(
			"%w: %d bytes exceeds the %d-byte cap",
			ErrMalformedAnswer,
			len(rendered),
			maxAnswerBytes,
		)
	}
	if !json.Valid([]byte(rendered)) {
		return nil, fmt.Errorf("%w on %q", ErrMalformedAnswer, r.descriptor.ID)
	}
	return []byte(rendered), nil
}

func expressibleKeys(responses map[string]string) (keys []string) {
	keys = make([]string, 0, len(responses))
	for key, template := range responses {
		if strings.TrimSpace(template) != "" {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	return keys
}
