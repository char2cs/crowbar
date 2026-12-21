package discovery

import (
	"net/http"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/manifestfetch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelcatalog"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelprobe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/slashprobe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func APISteps(
	d *descriptor.Descriptor,
	sel Selection,
) []descriptor.InjectStep {
	return modelcatalog.APISteps(d, sel)
}

func Efforts(
	d *descriptor.Descriptor,
	model string,
) []string {
	return modelcatalog.Efforts(d, model)
}

func Models(
	d *descriptor.Descriptor,
) []string {
	return modelcatalog.Models(d)
}

func New(
	prober ModelProber,
	fetch ManifestFetch,
) Discovery {
	return modelcatalog.New(prober.Probe, prober.ProbeManifest, prober.MapManifestDoc, prober.Fingerprint, fetch.Policy)
}

func NewInventory(
	live Discovery,
	home string,
	manifest []byte,
) Inventory {
	return modelcatalog.NewInventory(live, home, manifest)
}

func NewManifestFetch(
	prefs port.Store[selection.ManifestSetting, string],
) ManifestFetch {
	return manifestfetch.NewFetch(prefs)
}

func NewManifestHTTPFetcher(
	client *http.Client,
) ManifestHTTPFetcher {
	return manifestfetch.NewHTTPFetcher(client)
}

func NewModelProber(
	exec ModelExecutor,
	paths ModelPaths,
	fetcher ManifestFetcher,
) ModelProber {
	return modelprobe.NewProber(exec, paths, fetcher)
}

func NewSlashProber(
	exec SlashExecutor,
	paths ModelPaths,
) SlashProber {
	return slashprobe.NewProber(exec, paths)
}

func RestartRequired(
	d *descriptor.Descriptor,
	launched Selection,
	desired Selection,
) bool {
	return modelcatalog.RestartRequired(d, launched, desired)
}

func Steps(
	d *descriptor.Descriptor,
	sel Selection,
) []descriptor.InjectStep {
	return modelcatalog.Steps(d, sel)
}
