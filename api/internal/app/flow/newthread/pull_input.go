package newthread

import "github.com/char2cs/crowbar/api/internal/domain"

type PullInput struct {
	Ext    domain.ExtensionID
	Space  string
	Folder string
}
