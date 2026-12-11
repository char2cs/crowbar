package extui

import "github.com/char2cs/crowbar/api/internal/domain"

type ActionRequest struct {
	Extension domain.ExtensionID
	Action    string
	Values    string
	Caller    Caller
	SpaceID   string
	FolderID  string
	ThreadID  string
}
