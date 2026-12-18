package discovery

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/manifestfetch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelcatalog"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelprobe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelshape"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/probecmd"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/slashprobe"
)

type Discovery = modelcatalog.Discovery

type Inventory = modelcatalog.Inventory

type ManifestFetch = manifestfetch.Fetch

type ManifestFetcher = modelprobe.ManifestFetcher

type ManifestHTTPFetcher = manifestfetch.HTTPFetcher

type ModelExecutor = probecmd.ModelExecutor

type ModelPaths = modelshape.ModelPaths

type ModelProbeOptions = probecmd.ModelProbeOptions

type ModelProber = modelprobe.Prober

type Selection = modelcatalog.Selection

type SlashExecutor = slashprobe.Executor

type SlashProber = slashprobe.Prober
