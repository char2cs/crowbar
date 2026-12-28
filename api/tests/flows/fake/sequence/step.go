package sequence

import (
	"bytes"
	"errors"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/fake/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/disrupt"
	"github.com/char2cs/crowbar/api/tests/flows/fake/inquiry"
	"github.com/char2cs/crowbar/api/tests/flows/fake/progress"
	"github.com/char2cs/crowbar/api/tests/flows/fake/toolcall"
	"github.com/char2cs/crowbar/api/tests/flows/fake/utter"

	"gopkg.in/yaml.v3"
)

const (
	keyDo     = "do"
	keyOn     = "on"
	pairWidth = 2
)

var ErrNotMapping = errors.New("script: step is not a mapping")

type Step struct {
	Kind   contract.Kind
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
	kind contract.Kind,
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
			kind = contract.Kind(value.Value)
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
	k contract.Kind,
) (
	action contract.Action,
	err error,
) {
	build, known := payloads()[k]
	if !known {
		return nil, fmt.Errorf("resolve kind %q: %w", string(k), contract.ErrUnknownKind)
	}
	return build(), nil
}

func payloads() map[contract.Kind]func() contract.Action {
	return map[contract.Kind]func() contract.Action{
		contract.KindText:        func() contract.Action { return &utter.Text{} },
		contract.KindEcho:        func() contract.Action { return &utter.Echo{} },
		contract.KindReason:      func() contract.Action { return &utter.Text{} },
		contract.KindSleep:       func() contract.Action { return &disrupt.Sleep{} },
		contract.KindHang:        func() contract.Action { return nil },
		contract.KindHold:        func() contract.Action { return &disrupt.Hold{} },
		contract.KindGarbage:     func() contract.Action { return &disrupt.Garbage{} },
		contract.KindPost:        func() contract.Action { return &utter.Post{} },
		contract.KindTool:        func() contract.Action { return &toolcall.Tool{} },
		contract.KindAsk:         func() contract.Action { return &inquiry.Ask{} },
		contract.KindElicit:      func() contract.Action { return &inquiry.Elicit{} },
		contract.KindSubagent:    func() contract.Action { return &Subagent{} },
		contract.KindPlan:        func() contract.Action { return &progress.Plan{} },
		contract.KindPlanStep:    func() contract.Action { return &progress.PlanStep{} },
		contract.KindTelemetry:   func() contract.Action { return &progress.Telemetry{} },
		contract.KindDiff:        func() contract.Action { return &utter.Diff{} },
		contract.KindCompact:     func() contract.Action { return &disrupt.Compact{} },
		contract.KindRepeat:      func() contract.Action { return &Repeat{} },
		contract.KindSlowExit:    func() contract.Action { return &disrupt.Sleep{} },
		contract.KindLoseSession: func() contract.Action { return nil },
		contract.KindStop:        func() contract.Action { return &Stop{} },
		contract.KindFail:        func() contract.Action { return &disrupt.Fail{} },
		contract.KindScreen:      func() contract.Action { return &utter.Screen{} },
		contract.KindExit:        func() contract.Action { return &disrupt.Exit{} },
		contract.KindMCP:         func() contract.Action { return &toolcall.MCP{} },
		contract.KindReceipt:     func() contract.Action { return &progress.Receipt{} },
		contract.KindRefuse:      func() contract.Action { return nil },
		contract.KindDraft:       func() contract.Action { return &utter.Draft{} },
		contract.KindJoin:        func() contract.Action { return nil },
		contract.KindIgnore:      func() contract.Action { return nil },
		contract.KindQuitStop:    func() contract.Action { return &inquiry.QuitStop{} },
		contract.KindRetry:       func() contract.Action { return &Retry{} },
		contract.KindRelease:     func() contract.Action { return &disrupt.Release{} },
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
