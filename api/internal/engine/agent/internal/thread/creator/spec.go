package creator

import "github.com/char2cs/crowbar/api/internal/domain/extension/threadflow"

type Spec struct {
	ID              string
	SpaceID         string
	Folder          string
	ParentThread    string
	Title           string
	Prompt          string
	ProviderID      string
	Model           string
	Effort          string
	PermissionLevel string
	Surface         string
	Cwd             string
	CreatedBy       string
	Background      bool
	Flow            threadflow.Ref
}
