package scenario

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
)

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
	variant Variant,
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

func (c Call) validateOverrides(
	listed []Variant,
) error {
	overrides, err := c.overrides()
	if err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(overrides)) {
		if !slices.Contains(listed, Variant(name)) {
			return fmt.Errorf("validate expect %s %q: %w", expectVariantsKey, name, ErrUnlistedVariant)
		}
	}
	return nil
}

func (s Step) calls() (calls []*Call) {
	for _, call := range []*Call{s.Post, s.Get} {
		if call != nil {
			calls = append(calls, call)
		}
	}
	if s.GetUntil != nil {
		calls = append(calls, &s.GetUntil.Call)
	}
	return calls
}

func (s Scenario) validateOverrides() error {
	var calls []*Call
	for _, step := range s.When {
		calls = append(calls, step.calls()...)
		for version := range step.Versions {
			calls = append(calls, step.forVersion(version).calls()...)
		}
	}
	for _, check := range s.Then {
		if check.Get != nil {
			calls = append(calls, check.Get)
		}
	}
	for _, call := range calls {
		if err := call.validateOverrides(s.Variants); err != nil {
			return err
		}
	}
	return nil
}

func (s Scenario) ForVariant(
	variant Variant,
	version daemon.APIVersion,
) Scenario {
	s.When = slices.Clone(s.When)
	for index := range s.When {
		s.When[index] = s.When[index].forVersion(version).forVariant(variant)
	}
	s.Then = slices.Clone(s.Then)
	for index := range s.Then {
		s.Then[index].Get = resolvedCall(s.Then[index].Get, variant)
	}
	return s
}

func (s Step) forVariant(
	variant Variant,
) Step {
	s.Post = resolvedCall(s.Post, variant)
	s.Get = resolvedCall(s.Get, variant)
	if s.GetUntil != nil {
		until := *s.GetUntil
		until.Expect = until.ExpectFor(variant)
		s.GetUntil = &until
	}
	return s
}

func resolvedCall(
	call *Call,
	variant Variant,
) *Call {
	if call == nil {
		return nil
	}
	resolved := *call
	resolved.Expect = call.ExpectFor(variant)
	return &resolved
}
