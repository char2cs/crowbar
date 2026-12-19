package contract

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type ContextCall struct {
	ContextScope
	IdempotencyKey  idempotency.Key
	Params          []model.Param
	PendingThreadID thread.ID
	RetryState      json.RawMessage
	Consent         *consent.DeleteConsent
	RetryOf         model.FolderKey
	Operation       string
}
