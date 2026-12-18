package answerrender

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

var (
	ErrNotAnswerable = errors.New("agents: provider declares no answer channel for this event")

	ErrUnsupportedDecision = errors.New("agents: provider cannot express this decision")

	ErrMalformedAnswer = errors.New("agents: rendered answer is not valid JSON")
)

const maxAnswerBytes = 256 << 10

type AnswerRenderer struct {
	descriptor *descriptor.Descriptor
}

func NewAnswerRenderer(d *descriptor.Descriptor) AnswerRenderer {
	return AnswerRenderer{descriptor: d}
}

func (r AnswerRenderer) AnswerCapability(canonical string) (
	model.AnswerCapability,
	bool,
) {
	if r.descriptor == nil {
		return model.AnswerCapability{}, false
	}
	event, ok := r.descriptor.AnswerFor(canonical)
	if !ok {
		return model.AnswerCapability{}, false
	}
	keys := expressibleKeys(event.Responses)
	if len(keys) == 0 {
		return model.AnswerCapability{}, false
	}
	return model.AnswerCapability{
		Wait: time.Duration(event.TimeoutSeconds) * time.Second,
		Keys: keys,
	}, true
}

func (r AnswerRenderer) RenderAnswer(
	canonical string,
	raw []byte,
	decision model.AnswerDecision,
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

func (r AnswerRenderer) EndsAtAction() bool {
	return r.descriptor.Events[descriptor.HookMessageDelta].EndsAtAction
}

func (r AnswerRenderer) checked(rendered string) (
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
