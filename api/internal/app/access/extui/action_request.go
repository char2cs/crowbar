package extui

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

type ActionRequest struct {
	Extension domain.ExtensionID
	Action    string
	Values    string
	Caller    Caller
	SpaceID   string
	FolderID  string
	ThreadID  string

	OperationID string

	Consent       *operation.DeleteConsent
	ResumeConsent *operation.DeleteConsent
}
