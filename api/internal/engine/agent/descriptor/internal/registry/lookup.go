package registry

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/parse"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

var ErrUnknown = problem.New(problem.AgentNotStarted, "This agent was removed. Add it again to continue.")

func (r *registry) Get(
	ctx context.Context,
	id string,
	accept func(raw []byte) bool,
) (
	*spec.Descriptor,
	error,
) {
	return r.resolve(ctx, id, accept)
}

func (r *registry) List(
	ctx context.Context,
	accept func(raw []byte) bool,
) (
	[]*spec.Descriptor,
	error,
) {
	return r.resolveAll(ctx, accept)
}

func (r *registry) load(raw []byte) (
	*spec.Descriptor,
	error,
) {
	return parsedOnce(&r.mu, r.loaded, raw, r.loading)()
}

func (r *registry) loading(raw []byte) func() (*spec.Descriptor, error) {
	held := slices.Clone(raw)
	return sync.OnceValues(func() (
		*spec.Descriptor,
		error,
	) {
		return r.parse(held)
	})
}

func (r *registry) parse(raw []byte) (
	*spec.Descriptor,
	error,
) {
	d, err := parse.Parse(raw)
	if err != nil {
		return nil, err
	}
	if d.Icon != "" && r.icons.Validate(d.Icon) != nil {
		d.Icon = ""
	}
	if err := rule.Apply(d); err != nil {
		return nil, err
	}
	return d, nil
}

func (r *registry) resolve(
	ctx context.Context,
	id string,
	accept func(raw []byte) bool,
) (
	*spec.Descriptor,
	error,
) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !validID(id) {
		return nil, fmt.Errorf("agents: provider %q: %w", id, ErrUnknown)
	}
	if data, ok := r.acceptedOverride(id, accept); ok {
		return r.load(data)
	}
	data, err := r.embeddedFile(id)
	if err != nil {
		return nil, fmt.Errorf("agents: provider %q: %w", id, ErrUnknown)
	}
	return r.load(data)
}

func (r *registry) acceptedOverride(
	id string,
	accept func(raw []byte) bool,
) (
	data []byte,
	ok bool,
) {
	path := r.OverridePath(id)
	if path == "" {
		return nil, false
	}
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, false
	}
	return data, accept == nil || accept(data) || !r.hasEmbedded(id)
}

func (r *registry) resolveAll(
	ctx context.Context,
	accept func(raw []byte) bool,
) (
	out []*spec.Descriptor,
	err error,
) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	ids, err := r.allIDs()
	if err != nil {
		return nil, fmt.Errorf("agents: list embedded descriptors: %w", err)
	}
	out = make([]*spec.Descriptor, 0, len(ids))
	for id := range ids {
		if d, err := r.resolve(ctx, id, accept); err == nil {
			out = append(out, d)
		}
	}
	slices.SortFunc(out, compareByID)
	return out, nil
}

func compareByID(
	left *spec.Descriptor,
	right *spec.Descriptor,
) int {
	return strings.Compare(left.ID, right.ID)
}
