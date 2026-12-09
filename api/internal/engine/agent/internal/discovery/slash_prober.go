package discovery

import (
	"context"
	"errors"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

const catalogUnavailablePrefix = "Plugin skills could not be listed: "

type SlashProber struct {
	exec  SlashExecutor
	paths ModelPaths
}

func NewSlashProber(
	exec SlashExecutor,
	paths ModelPaths,
) *SlashProber {
	return &SlashProber{exec: exec, paths: paths}
}

func (p *SlashProber) Probe(
	ctx context.Context,
	d *descriptor.Descriptor,
	opts ModelProbeOptions,
) (
	model.SlashCatalog,
	error,
) {
	if d == nil || d.Presentation.SlashCatalog == nil {
		return model.SlashCatalog{}, ErrCatalogUnsupported
	}
	cwd, err := validWorkdir(opts.Cwd)
	if err != nil {
		return model.SlashCatalog{}, ErrCatalogInvalidWorkdir
	}
	sc := d.Presentation.SlashCatalog
	static := staticItems(sc, cwd)
	probed, err := p.probeWith(ctx, d, p.exec.Command(d, cwd, opts, sc.EffectiveMaxStdoutBytes()))
	if err != nil {
		return partialCatalog(ctx, d, static, err)
	}
	probed.Items = append(static, probed.Items...)
	return probed, nil
}

func (p *SlashProber) probeWith(
	ctx context.Context,
	d *descriptor.Descriptor,
	runner ModelRunner,
) (
	model.SlashCatalog,
	error,
) {
	sc := d.Presentation.SlashCatalog
	adapter, ok := slashAdapterFor(sc.Pipeline.Adapter, p.paths)
	if !ok {
		return model.SlashCatalog{}, ErrCatalogMalformedOutput
	}
	probeCtx, cancel := context.WithTimeout(ctx, time.Duration(sc.EffectiveTimeoutMS())*time.Millisecond)
	defer cancel()
	result, err := adapter.Probe(probeCtx, sc, runner)
	if err != nil {
		return model.SlashCatalog{}, classifyProbe(ctx.Err(), probeCtx.Err(), err)
	}
	items, truncation := mapItems(result.Candidates, sc.Pipeline.Item, sc.EffectiveMaxItems())
	warnings := append(result.Warnings, truncation...)
	return model.SlashCatalog{
		ProviderID:   d.ID,
		Completeness: string(sc.Completeness),
		Items:        items,
		Warnings:     mergeWarnings(completenessWarnings(sc.Completeness), warnings...),
	}, nil
}

func partialCatalog(
	ctx context.Context,
	d *descriptor.Descriptor,
	static []model.SlashCatalogItem,
	err error,
) (
	model.SlashCatalog,
	error,
) {
	noStatic := len(static) == 0
	if noStatic || ctx.Err() != nil {
		return model.SlashCatalog{}, err
	}
	return model.SlashCatalog{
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
		return ErrProbeTimeout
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
