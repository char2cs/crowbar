package model

import (
	"encoding/json"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Context struct {
	HostID          string
	SpaceID         string
	SpaceRoot       string
	FolderID        string
	FolderKey       FolderKey
	ThreadID        domain.ThreadID
	Origin          Origin
	Caller          domain.ExtensionID
	Deadline        time.Time
	TraceID         domain.TraceID
	IdempotencyKey  domain.IdempotencyKey
	Params          []Param
	PendingThreadID domain.ThreadID
	RetryState      json.RawMessage
	Consent         *operation.DeleteConsent
	OwnedFolder     FolderKey
	Cwd             string
	RetryOf         FolderKey
	Operation       string
}
