package modellist

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/probe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/modelshape"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type listing struct {
	exec   ModelExecutor
	paths  modelshape.Paths
	render rendering
}

func NewModels(
	exec ModelExecutor,
	paths modelshape.Paths,
) Models {
	return &listing{exec: exec, paths: paths, render: rendering{paths: paths}}
}

func (p *listing) Probe(
	ctx context.Context,
	d *descriptor.Descriptor,
	opts spawn.ProbeOptions,
) (
	found []modelshape.Shape,
	err error,
) {
	if !declaresDiscovery(d) {
		return nil, probe.ErrUnsupported
	}
	disc := d.Model.Discover
	cwd, err := probe.ValidWorkdir(opts.Cwd)
	if err != nil {
		return nil, err
	}
	timeout := time.Duration(disc.EffectiveTimeoutMS()) * time.Millisecond
	probeCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	raw, err := p.fetch(probeCtx, d, cwd, opts)
	if err != nil {
		return nil, err
	}
	var doc any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, probe.ErrMalformedOutput
	}
	rows := p.paths.Select([]any{doc}, disc.ItemsPath)
	found = p.render.mapModels(rows, discoverMapping(d))
	if root, ok := doc.(map[string]any); ok {
		p.flagCurrent(found, disc.CurrentID, root)
	}
	return found, nil
}

func declaresDiscovery(d *descriptor.Descriptor) bool {
	return d != nil && d.Model != nil && d.Model.Discover != nil
}

func (p *listing) flagCurrent(
	found []modelshape.Shape,
	template string,
	reply map[string]any,
) {
	id, ok := p.render.render(template, reply)
	if !ok {
		return
	}
	for i := range found {
		found[i].Default = found[i].ID == id
	}
}

func (p *listing) fetch(
	ctx context.Context,
	d *descriptor.Descriptor,
	cwd string,
	opts spawn.ProbeOptions,
) (
	raw []byte,
	err error,
) {
	disc := d.Model.Discover
	limit := disc.EffectiveMaxStdoutBytes()
	if disc.API == nil {
		return p.exec.Command(d, cwd, opts, limit).Run(ctx, disc.Command)
	}
	raw, err = p.exec.Call(ctx, d, cwd, opts, disc.API.Call, disc.API.Params)
	if err != nil {
		return nil, fmt.Errorf("discovery: %s: %w", d.ID, err)
	}
	if len(raw) > limit {
		return nil, probe.ErrMalformedOutput
	}
	return raw, nil
}

func discoverMapping(d *descriptor.Descriptor) (mapping modelshape.ItemMapping) {
	disc := d.Model.Discover
	mapping = modelshape.ItemMapping{
		OrderBy: disc.OrderBy,
		Item: modelshape.ItemShape{
			Each:          disc.Item.Each,
			ID:            disc.Item.ID,
			Label:         disc.Item.Label,
			Efforts:       disc.Item.Efforts,
			DefaultEffort: disc.Item.DefaultEffort,
		},
	}
	if m := disc.KeepWhen; m != nil {
		mapping.KeepWhen = &modelshape.FieldMatch{Field: m.Field, Equals: m.Equals}
	}
	if m := disc.DefaultWhen; m != nil {
		mapping.DefaultWhen = &modelshape.FieldMatch{Field: m.Field, Equals: m.Equals}
	}
	return mapping
}

func (p *listing) Fingerprint(cmd string) string {
	path := p.exec.Executable(cmd)
	info, err := os.Stat(path)
	if err != nil {
		return path
	}
	return fmt.Sprintf("%s:%d:%d", path, info.Size(), info.ModTime().UnixNano())
}
