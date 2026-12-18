package sequence

import (
	"bytes"
	"errors"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/disrupt"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/inquiry"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/progress"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/stepkind"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/toolcall"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/utter"

	"gopkg.in/yaml.v3"
)

const (
	keyDo     = "do"
	keyOn     = "on"
	pairWidth = 2
)

var ErrNotMapping = errors.New("script: step is not a mapping")

type Step struct {
	Kind   stepkind.Kind
	Action contract.Action
	On     string
}

func (s *Step) UnmarshalYAML(node *yaml.Node) error {
	kind, on, rest, err := splitKind(node)
	if err != nil {
		return err
	}
	action, err := payload(kind)
	if err != nil {
		return err
	}
	s.Kind = kind
	s.Action = action
	s.On = on
	if action == nil {
		return decodeStrict(rest, &struct{}{})
	}
	return decodeStrict(rest, action)
}

func (s Step) Validate() error {
	if s.Action == nil {
		return nil
	}
	if err := s.Action.Validate(); err != nil {
		return fmt.Errorf("validate step %s: %w", string(s.Kind), err)
	}
	return nil
}

func splitKind(node *yaml.Node) (
	kind stepkind.Kind,
	on string,
	rest *yaml.Node,
	err error,
) {
	if node.Kind != yaml.MappingNode {
		return "", "", nil, ErrNotMapping
	}
	rest = &yaml.Node{Kind: yaml.MappingNode, Tag: node.Tag}
	for index := 0; index+1 < len(node.Content); index += pairWidth {
		key, value := node.Content[index], node.Content[index+1]
		if key.Value == keyDo {
			kind = stepkind.Kind(value.Value)
			continue
		}
		if key.Value == keyOn {
			on = value.Value
			continue
		}
		rest.Content = append(rest.Content, key, value)
	}
	if kind == "" {
		return "", "", nil, fmt.Errorf("read step: %q: %w", keyDo, contract.ErrMissingField)
	}
	return kind, on, rest, nil
}

func decodeStrict(
	node *yaml.Node,
	target any,
) error {
	data, err := yaml.Marshal(node)
	if err != nil {
		return fmt.Errorf("decode step: %w", err)
	}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err = decoder.Decode(target); err != nil {
		return fmt.Errorf("decode step: %w", err)
	}
	return nil
}

func payload(
	k stepkind.Kind,
) (
	action contract.Action,
	err error,
) {
	build, known := payloads()[k]
	if !known {
		return nil, fmt.Errorf("resolve kind %q: %w", string(k), stepkind.ErrUnknownKind)
	}
	return build(), nil
}

func payloads() map[stepkind.Kind]func() contract.Action {
	return map[stepkind.Kind]func() contract.Action{
		stepkind.KindText:        func() contract.Action { return &utter.Text{} },
		stepkind.KindEcho:        func() contract.Action { return &utter.Echo{} },
		stepkind.KindReason:      func() contract.Action { return &utter.Text{} },
		stepkind.KindSleep:       func() contract.Action { return &disrupt.Sleep{} },
		stepkind.KindHang:        func() contract.Action { return nil },
		stepkind.KindGarbage:     func() contract.Action { return &disrupt.Garbage{} },
		stepkind.KindPost:        func() contract.Action { return &utter.Post{} },
		stepkind.KindTool:        func() contract.Action { return &toolcall.Tool{} },
		stepkind.KindAsk:         func() contract.Action { return &inquiry.Ask{} },
		stepkind.KindElicit:      func() contract.Action { return &inquiry.Elicit{} },
		stepkind.KindSubagent:    func() contract.Action { return &Subagent{} },
		stepkind.KindPlan:        func() contract.Action { return &progress.Plan{} },
		stepkind.KindPlanStep:    func() contract.Action { return &progress.PlanStep{} },
		stepkind.KindTelemetry:   func() contract.Action { return &progress.Telemetry{} },
		stepkind.KindDiff:        func() contract.Action { return &utter.Diff{} },
		stepkind.KindCompact:     func() contract.Action { return &disrupt.Compact{} },
		stepkind.KindRepeat:      func() contract.Action { return &Repeat{} },
		stepkind.KindSlowExit:    func() contract.Action { return &disrupt.Sleep{} },
		stepkind.KindLoseSession: func() contract.Action { return nil },
		stepkind.KindStop:        func() contract.Action { return &Stop{} },
		stepkind.KindFail:        func() contract.Action { return &disrupt.Fail{} },
		stepkind.KindScreen:      func() contract.Action { return &utter.Screen{} },
		stepkind.KindExit:        func() contract.Action { return &disrupt.Exit{} },
		stepkind.KindMCP:         func() contract.Action { return &toolcall.MCP{} },
		stepkind.KindReceipt:     func() contract.Action { return &progress.Receipt{} },
		stepkind.KindRefuse:      func() contract.Action { return nil },
		stepkind.KindDraft:       func() contract.Action { return &utter.Draft{} },
		stepkind.KindJoin:        func() contract.Action { return nil },
		stepkind.KindIgnore:      func() contract.Action { return nil },
		stepkind.KindQuitStop:    func() contract.Action { return &inquiry.QuitStop{} },
		stepkind.KindRetry:       func() contract.Action { return &Retry{} },
		stepkind.KindRelease:     func() contract.Action { return &disrupt.Release{} },
	}
}

func ValidateSteps(steps []Step) error {
	for _, step := range steps {
		if err := step.Validate(); err != nil {
			return err
		}
	}
	return nil
}

func (s Step) AppliesTo(
	prompt string,
) bool {
	return strings.Contains(prompt, s.On)
}
