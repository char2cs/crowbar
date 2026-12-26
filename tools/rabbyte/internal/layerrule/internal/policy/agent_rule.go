package policy

import (
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/layerrule/internal/place"
)

const (
	agentEngine      = "engine/agent"
	agentStagePrefix = agentEngine + place.StageMarker
	agentReason      = "agent stage %s may import only %s"
	domainToken      = "domain"
	coreToken        = "core"
	portToken        = "port"
	descriptorToken  = "descriptor"
	threadStage      = "thread"
	transcriptStage  = "transcript"
	modelName        = "model"
	spawnStage       = "spawn"
	protocolStage    = "protocol"
	mappingStage     = "mapping"
	mcpinjectStage   = "mcpinject"
	providerStage    = "provider"
	discoveryStage   = "discovery"
	hookStage        = "hook"
	lifecycleStage   = "lifecycle"
	promptStage      = "prompt"
	attachmentStage  = "attachment"
	snapshotStage    = "snapshot"
)

func agentStageRule(
	from place.Place,
	to place.Place,
) string {
	stage, isStage := agentStage(from)
	if !isStage {
		return ""
	}
	allowed, known := agentImports()[stage]
	token := agentToken(to)
	unrestricted := !known || token == ""
	leaf := token == modelName || token == portToken
	permitted := leaf || slices.Contains(allowed, token)
	if unrestricted || permitted {
		return ""
	}
	return fmt.Sprintf(agentReason, stage, strings.Join(allowed, ", "))
}

func agentStage(spot place.Place) (
	stage string,
	isStage bool,
) {
	rest, found := strings.CutPrefix(spot.Path, agentStagePrefix)
	if !found || spot.Layer != place.LayerEngine {
		return "", false
	}
	stage, _, _ = strings.Cut(rest, place.Separator)
	return stage, true
}

func agentToken(spot place.Place) string {
	switch {
	case spot.Layer == place.LayerDomain:
		return domainToken
	case spot.Layer == place.LayerCore:
		return coreToken
	case spot.Layer != place.LayerEngine:
		return ""
	case isAgentPort(spot.Path):
		return portToken
	case spot.Path == agentEngine+place.Separator+descriptorToken:
		return descriptorToken
	}
	stage, isStage := agentStage(spot)
	if !isStage {
		return ""
	}
	return stage
}

func agentImports() map[string][]string {
	return map[string][]string{
		threadStage:     {transcriptStage, modelName, domainToken, portToken},
		transcriptStage: {modelName, domainToken, portToken},
		providerStage:   {descriptorToken, domainToken, portToken},
		discoveryStage:  {descriptorToken, coreToken, portToken},
		spawnStage:      {modelName, descriptorToken, coreToken, portToken},
		protocolStage:   {modelName, descriptorToken, mappingStage},
		mappingStage:    {modelName, descriptorToken},
		hookStage:       {modelName, mappingStage, transcriptStage, threadStage, coreToken},
		mcpinjectStage:  {descriptorToken, coreToken, portToken},
		lifecycleStage:  {threadStage, transcriptStage, spawnStage, protocolStage, mcpinjectStage, portToken},
		promptStage:     {threadStage, protocolStage, mappingStage, transcriptStage},
		attachmentStage: {modelName, domainToken, portToken},
		snapshotStage:   {threadStage, transcriptStage, portToken},
	}
}

func isAgentPort(path string) bool {
	portRoot := agentEngine + place.Separator + place.PortDir
	return path == portRoot || strings.HasPrefix(path, portRoot+place.Separator)
}
