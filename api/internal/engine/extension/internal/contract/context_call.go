package contract

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type ContextCall struct {
	ContextScope
	IdempotencyKey  domain.IdempotencyKey
	Params          []model.Param
	PendingThreadID domain.ThreadID
	RetryState      json.RawMessage
	Consent         *operation.DeleteConsent
	RetryOf         model.FolderKey
	Operation       string
}
