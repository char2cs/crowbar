package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/importer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const (
	ChannelAPI   = model.ChannelAPI
	ChannelHooks = model.ChannelHooks
)

const (
	SurfaceChat     = model.SurfaceChat
	SurfaceTerminal = model.SurfaceTerminal
)

type Ports = port.Set

type ImportedOwner = importer.ImportedOwner

type ImportedThread = importer.ImportedThread
