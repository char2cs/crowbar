package extuiview

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
)

type ActionRequest struct {
	Extension extension.ID
	Action    string
	Values    string
	Caller    Caller
	SpaceID   string
	FolderID  string
	ThreadID  string

	OperationID string

	Consent       *consent.DeleteConsent
	ResumeConsent *consent.DeleteConsent
}
