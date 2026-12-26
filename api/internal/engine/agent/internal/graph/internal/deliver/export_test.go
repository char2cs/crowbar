package deliver

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/step"
)

func SpawnInput(
	in delivery.SpawnInput,
) step.Input {
	return spawnInput(in)
}

func ChatSelection(
	selection *modelselection.Selection,
) *modelselection.Chat {
	return chatSelection(selection)
}
