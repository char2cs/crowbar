package layerrule

import (
	"fmt"
	"slices"
	"strings"
)

const (
	agentEngine      = "engine/agent"
	agentStagePrefix = agentEngine + stageMarker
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
	from Place,
	to Place,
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

func agentStage(place Place) (
	stage string,
	isStage bool,
) {
	rest, found := strings.CutPrefix(place.Path, agentStagePrefix)
	if !found || place.Layer != LayerEngine {
		return "", false
	}
	stage, _, _ = strings.Cut(rest, separator)
	return stage, true
}

func agentToken(place Place) string {
	switch {
	case place.Layer == LayerDomain:
		return domainToken
	case place.Layer == LayerCore:
		return coreToken
	case place.Layer != LayerEngine:
		return ""
	case place.Path == agentEngine+separator+portDir:
		return portToken
	case place.Path == agentEngine+separator+descriptorToken:
		return descriptorToken
	}
	stage, isStage := agentStage(place)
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
