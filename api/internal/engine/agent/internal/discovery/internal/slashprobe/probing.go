package slashprobe

import (
	"context"
	"errors"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/slash"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/slashprobe/slashtext"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/modelshape"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/probe"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/process"
)

const (
	catalogUnavailablePrefix = "Plugin skills could not be listed: "
	completenessDeclared     = "declared"
)

type probing struct {
	exec  Executor
	paths modelshape.Paths
}

func NewProber(
	exec Executor,
	paths modelshape.Paths,
) Prober {
	return &probing{exec: exec, paths: paths}
}

func (p *probing) Probe(
	ctx context.Context,
	d *descriptor.Descriptor,
	opts spawn.ProbeOptions,
) (
	slash.Catalog,
	error,
) {
	if d == nil || d.Presentation.SlashCatalog == nil {
		return slash.Catalog{}, probe.ErrCatalogUnsupported
	}
	cwd, err := probe.ValidWorkdir(opts.Cwd)
	if err != nil {
		return slash.Catalog{}, probe.ErrCatalogInvalidWorkdir
	}
	sc := d.Presentation.SlashCatalog
	static := slashtext.StaticItems(sc, cwd)
	probed, err := p.probeWith(ctx, d, p.exec.Command(d, cwd, opts, sc.EffectiveMaxStdoutBytes()))
	if err != nil {
		return partialCatalog(ctx, d, static, err)
	}
	probed.Items = append(static, probed.Items...)
	return probed, nil
}

func (p *probing) Declared(
	d *descriptor.Descriptor,
	cwd string,
) slash.Catalog {
	if d == nil || d.Presentation.SlashCatalog == nil {
		return slash.Catalog{Completeness: string(descriptor.CatalogCompletenessComplete)}
	}
	return slash.Catalog{
		ProviderID:   d.ID,
		Completeness: completenessDeclared,
		Items:        slashtext.StaticItems(d.Presentation.SlashCatalog, cwd),
	}
}

func (p *probing) probeWith(
	ctx context.Context,
	d *descriptor.Descriptor,
	runner process.Probe,
) (
	slash.Catalog,
	error,
) {
	sc := d.Presentation.SlashCatalog
	adapter, ok := adapterFor(sc.Pipeline.Adapter, p.paths)
	if !ok {
		return slash.Catalog{}, probe.ErrCatalogMalformedOutput
	}
	probeCtx, cancel := context.WithTimeout(ctx, time.Duration(sc.EffectiveTimeoutMS())*time.Millisecond)
	defer cancel()
	result, err := adapter.Probe(probeCtx, sc, runner)
	if err != nil {
		return slash.Catalog{}, classifyProbe(ctx.Err(), probeCtx.Err(), err)
	}
	items, truncation := slashtext.MapItems(result.Candidates, sc.Pipeline.Item, sc.EffectiveMaxItems())
	warnings := append(result.Warnings, truncation...)
	return slash.Catalog{
		ProviderID:   d.ID,
		Completeness: string(sc.Completeness),
		Items:        items,
		Warnings:     slashtext.MergeWarnings(completenessWarnings(sc.Completeness), warnings...),
	}, nil
}

func partialCatalog(
	ctx context.Context,
	d *descriptor.Descriptor,
	static []slash.CatalogItem,
	err error,
) (
	slash.Catalog,
	error,
) {
	noStatic := len(static) == 0
	if noStatic || ctx.Err() != nil {
		return slash.Catalog{}, err
	}
	return slash.Catalog{
		ProviderID:   d.ID,
		Completeness: string(d.Presentation.SlashCatalog.Completeness),
		Items:        static,
		Warnings:     []string{catalogUnavailablePrefix + err.Error()},
	}, nil
}

func classifyProbe(
	parentErr error,
	probeErr error,
	err error,
) error {
	timedOut := errors.Is(probeErr, context.DeadlineExceeded)
	if timedOut && parentErr == nil {
		return probe.ErrProbeTimeout
	}
	if parentErr != nil {
		return parentErr
	}
	return err
}

func completenessWarnings(c descriptor.CatalogCompleteness) []string {
	switch c {
	case descriptor.CatalogCompletenessModelVisible:
		return []string{
			"This catalog contains model-visible skills and may differ from the provider's native menu.",
		}
	case descriptor.CatalogCompletenessPluginOnly:
		return []string{
			"This catalog contains enabled plugin skills only; standalone skills may be available in the native terminal.",
		}
	case descriptor.CatalogCompletenessComplete:
		fallthrough
	default:
		return []string{}
	}
}
