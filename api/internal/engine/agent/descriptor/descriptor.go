package descriptor

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/core/svgicon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/parse"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

type Descriptor = spec.Descriptor

var (
	ErrUnknown = fmt.Errorf("agents: unknown provider")
	ErrInvalid = text.ErrInvalidDescriptor
)

func New(homeDir string) *Registry {
	return &Registry{homeDir: homeDir, icons: svgicon.NewValidator()}
}

func (r *Registry) load(raw []byte) (
	*Descriptor,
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

func (r *Registry) resolve(
	ctx context.Context,
	id string,
	accept func(raw []byte) bool,
) (
	*Descriptor,
	error,
) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !validID(id) {
		return nil, fmt.Errorf("%w: %q", ErrUnknown, id)
	}
	if data, ok := acceptedOverride(r.homeDir, id, accept); ok {
		return r.load(data)
	}
	data, err := embeddedFile(id)
	if err != nil {
		return nil, fmt.Errorf("%w: %q", ErrUnknown, id)
	}
	return r.load(data)
}

func acceptedOverride(
	homeDir string,
	id string,
	accept func(raw []byte) bool,
) (
	data []byte,
	ok bool,
) {
	path := overridePath(homeDir, id)
	if path == "" {
		return nil, false
	}
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, false
	}
	return data, accept == nil || accept(data) || !hasEmbedded(id)
}

func (r *Registry) resolveAll(
	ctx context.Context,
	accept func(raw []byte) bool,
) (
	out []*Descriptor,
	err error,
) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	ids, err := allIDs(r.homeDir)
	if err != nil {
		return nil, fmt.Errorf("agents: list embedded descriptors: %w", err)
	}
	out = make([]*Descriptor, 0, len(ids))
	for id := range ids {
		if d, err := r.resolve(ctx, id, accept); err == nil {
			out = append(out, d)
		}
	}
	slices.SortFunc(out, compareByID)
	return out, nil
}

func compareByID(
	left *Descriptor,
	right *Descriptor,
) int {
	return strings.Compare(left.ID, right.ID)
}
