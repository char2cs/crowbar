package registry

import "github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"

type Outcome = record.Outcome

const (
	OutcomeInstall          = record.OutcomeInstall
	OutcomeAlreadyInstalled = record.OutcomeAlreadyInstalled
	OutcomeUpdate           = record.OutcomeUpdate
)
