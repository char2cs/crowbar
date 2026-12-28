package offer

import (
	"context"
	"fmt"
	"os"
	"slices"

	domainagent "github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
)

const (
	compactEvent   = "compact_start"
	shellStopEvent = "shell_stop"
	apiTransport   = "api"
)

type sourcing struct {
	list    func(ctx context.Context, accept func(raw []byte) bool) ([]*descriptor.Descriptor, error)
	models  ModelInventory
	efforts EffortInventory
	bin     env.BinPath
	custom  func(id string) bool
}

func NewSource(
	list func(ctx context.Context, accept func(raw []byte) bool) ([]*descriptor.Descriptor, error),
	models ModelInventory,
	efforts EffortInventory,
	bin env.BinPath,
	custom func(id string) bool,
) Source {
	return &sourcing{list: list, models: models, efforts: efforts, bin: bin, custom: custom}
}

func (o *sourcing) Providers(
	ctx context.Context,
) (
	offered []domainagent.Provider,
	err error,
) {
	listed, err := o.list(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("agent: offered providers: descriptors: %w", err)
	}
	offered = make([]domainagent.Provider, 0, len(listed))
	for _, d := range listed {
		o.models.Refresh(ctx, d)
		offered = append(offered, o.offer(d))
	}
	return offered, nil
}

func (o *sourcing) offer(
	d *descriptor.Descriptor,
) domainagent.Provider {
	models := o.models.Models(d)
	return domainagent.Provider{
		ID:                  d.ID,
		DisplayName:         d.DisplayName,
		Icon:                d.Icon,
		Custom:              o.custom(d.ID),
		SignIn:              d.SignIn,
		Connected:           o.installed(d.Spawn.Cmd),
		Compaction:          sends(d, compactEvent),
		ShellStop:           sends(d, shellStopEvent),
		MCPSupported:        d.MCPWire.Supported(),
		ModelSelect:         d.Model != nil,
		EffortSelect:        d.Effort != nil,
		ActivityEvents:      d.DeclaredEvents(),
		Hotswap:             d.Runtime.Hotswap,
		PromptAcceptsDuring: acceptsDuring(d),
		HasTerminal:         d.Runtime.Transport != apiTransport || len(d.Runtime.API.Attach) > 0,
		TerminalStartHere:   d.SurfaceStartHere(descriptor.SurfaceTerminal),
		Models:              models,
		DefaultModel:        o.models.DefaultModel(d),
		Efforts:             o.effortsByModel(d, models),
		DefaultEfforts:      o.defaultEfforts(d, models),
		PermissionLevels:    permissionLevels(d),
	}
}

func (o *sourcing) installed(
	cmd string,
) bool {
	if cmd == "" {
		return false
	}
	info, err := os.Stat(o.bin.Resolve(cmd))
	return err == nil && !info.IsDir()
}

func (o *sourcing) effortsByModel(
	d *descriptor.Descriptor,
	models []string,
) (
	byModel map[string][]string,
) {
	if d.Effort == nil {
		return nil
	}
	for _, model := range append([]string{""}, models...) {
		levels := o.efforts.Efforts(d, model)
		if len(levels) == 0 {
			continue
		}
		if byModel == nil {
			byModel = map[string][]string{}
		}
		byModel[model] = levels
	}
	return byModel
}

func (o *sourcing) defaultEfforts(
	d *descriptor.Descriptor,
	models []string,
) (
	byModel map[string]string,
) {
	if d.Effort == nil {
		return nil
	}
	for _, model := range models {
		effort := o.efforts.DefaultEffort(d, model)
		if effort == "" {
			continue
		}
		if byModel == nil {
			byModel = map[string]string{}
		}
		byModel[model] = effort
	}
	return byModel
}

func sends(
	d *descriptor.Descriptor,
	canonical string,
) bool {
	event, declared := d.Events[canonical]
	return declared && !event.Out.Empty()
}

func acceptsDuring(
	d *descriptor.Descriptor,
) []string {
	submit := d.Presentation.PromptSubmit
	if submit == nil || submit.Type == nil {
		return nil
	}
	return slices.Clone(submit.Type.AcceptsDuring)
}

func permissionLevels(
	d *descriptor.Descriptor,
) (
	levels []string,
) {
	if d.PermissionLevels == nil {
		return nil
	}
	for _, level := range setting.PermissionLevels() {
		if _, declared := d.PermissionLevels.Levels[level]; declared {
			levels = append(levels, level)
		}
	}
	return levels
}
