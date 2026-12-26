package invoke

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

type Call struct {
	Action   string            `yaml:"action"`
	Args     map[string]any    `yaml:"args"`
	Headers  map[string]string `yaml:"headers"`
	Expect   map[string]any    `yaml:"expect"`
	Contains map[string]any    `yaml:"contains"`
	Ordered  map[string]any    `yaml:"ordered"`
}

func (c *Call) Validate() error {
	return kind.RequireText("action", c.Action)
}

const expectVariantsKey = "variants"

var (
	ErrUnlistedVariant = errors.New("scenario: expect override names a variant the scenario does not list")
	ErrBadOverride     = errors.New("scenario: expect variants must map a variant name to an expectation")
)

func (c Call) baseExpect() map[string]any {
	base := maps.Clone(c.Expect)
	delete(base, expectVariantsKey)
	return base
}

func (c Call) ExpectFor(
	variant condition.Variant,
) map[string]any {
	resolved := c.baseExpect()
	overrides, err := c.overrides()
	if err != nil {
		return resolved
	}
	override, found := overrides[string(variant)]
	if !found {
		return resolved
	}
	if resolved == nil {
		resolved = map[string]any{}
	}
	maps.Copy(resolved, override)
	return resolved
}

func (c Call) overrides() (
	found map[string]map[string]any,
	err error,
) {
	raw, present := c.Expect[expectVariantsKey]
	if !present {
		return nil, nil
	}
	entries, isMap := raw.(map[string]any)
	if !isMap {
		return nil, fmt.Errorf("validate expect %s: %w", expectVariantsKey, ErrBadOverride)
	}
	found = make(map[string]map[string]any, len(entries))
	for name, entry := range entries {
		expectation, isExpectation := entry.(map[string]any)
		if !isExpectation {
			return nil, fmt.Errorf("validate expect %s %q: %w", expectVariantsKey, name, ErrBadOverride)
		}
		found[name] = expectation
	}
	return found, nil
}

func (c Call) ValidateOverrides(
	listed []condition.Variant,
) error {
	overrides, err := c.overrides()
	if err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(overrides)) {
		if !slices.Contains(listed, condition.Variant(name)) {
			return fmt.Errorf("validate expect %s %q: %w", expectVariantsKey, name, ErrUnlistedVariant)
		}
	}
	return nil
}

func ResolvedCall(
	call *Call,
	variant condition.Variant,
) *Call {
	if call == nil {
		return nil
	}
	resolved := *call
	resolved.Expect = call.ExpectFor(variant)
	return &resolved
}
