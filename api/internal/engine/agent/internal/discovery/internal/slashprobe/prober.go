package slashprobe

import (
	"context"
	"errors"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/slash"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/capture"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelprobe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelshape"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/probecmd"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/slashinventory"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/slashtext"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const catalogUnavailablePrefix = "Plugin skills could not be listed: "

type Prober struct {
	exec  Executor
	paths modelshape.Paths
}

func NewProber(
	exec Executor,
	paths modelshape.Paths,
) *Prober {
	return &Prober{exec: exec, paths: paths}
}

func (p *Prober) Probe(
	ctx context.Context,
	d *descriptor.Descriptor,
	opts probecmd.ModelProbeOptions,
) (
	slash.Catalog,
	error,
) {
	if d == nil || d.Presentation.SlashCatalog == nil {
		return slash.Catalog{}, capture.ErrCatalogUnsupported
	}
	cwd, err := modelprobe.ValidWorkdir(opts.Cwd)
	if err != nil {
		return slash.Catalog{}, capture.ErrCatalogInvalidWorkdir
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

func (p *Prober) probeWith(
	ctx context.Context,
	d *descriptor.Descriptor,
	runner probecmd.ModelRunner,
) (
	slash.Catalog,
	error,
) {
	sc := d.Presentation.SlashCatalog
	adapter, ok := slashinventory.SlashAdapterFor(sc.Pipeline.Adapter, p.paths)
	if !ok {
		return slash.Catalog{}, capture.ErrCatalogMalformedOutput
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
		return capture.ErrProbeTimeout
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
	default:
		return []string{}
	}
}
