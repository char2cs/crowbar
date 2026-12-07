package command

import "github.com/char2cs/crowbar/api/internal/domain"

type Subject struct {
	Space  string
	Folder string
	Thread domain.ThreadID
}
