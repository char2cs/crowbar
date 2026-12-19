package model

import (
	"encoding/json"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/domain/trace"
)

type Context struct {
	HostID          string
	SpaceID         string
	SpaceRoot       string
	FolderID        string
	FolderKey       FolderKey
	ThreadID        thread.ID
	Origin          Origin
	Caller          extension.ID
	Deadline        time.Time
	TraceID         trace.ID
	IdempotencyKey  idempotency.Key
	Params          []Param
	PendingThreadID thread.ID
	RetryState      json.RawMessage
	Consent         *consent.DeleteConsent
	OwnedFolder     FolderKey
	Cwd             string
	RetryOf         FolderKey
	Operation       string
}
