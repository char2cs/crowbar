package record

import (
	asynxModels "github.com/char2cs/asynx/models"
)

const (
	EventKeyPrefix = "events:"
	EventPrefix    = "agentchat."
	AllEvents      = `^agentchat\.|^` + asynxModels.ForgetEventName + `$`
)
