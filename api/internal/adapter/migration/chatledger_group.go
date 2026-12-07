package migration

import (
	"time"
)

type chatledgerGroup struct {
	id, runnerID, provider string
	head                   *ChatledgerLegacyTurn
	replies                []ChatledgerLegacyTurn
	notice                 *ChatledgerLegacyTurn
	start, end             time.Time
	inferred               *ChatledgerLegacyInterruption
}
