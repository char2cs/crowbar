package discovery

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/manifestfetch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelcatalog"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelcatalog/inventory"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelcatalog/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelprobe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/slashprobe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/modelshape"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
)

type Discovery = lookup.Discovery

type Inventory = inventory.Inventory

type ManifestFetch = manifestfetch.Fetch

type ManifestFetcher = modelprobe.ManifestFetcher

type ManifestHTTPFetcher = manifestfetch.HTTPFetcher

type ModelExecutor = modelprobe.ModelExecutor

type ModelPaths = modelshape.Paths

type ModelProbeOptions = spawn.ProbeOptions

type ModelProber = modelprobe.Prober

type Selection = modelcatalog.Selection

type SlashExecutor = slashprobe.Executor

type SlashProber = slashprobe.Prober
