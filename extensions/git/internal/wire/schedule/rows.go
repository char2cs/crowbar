package schedule

import (
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
)

type Rows interface {
	Written(folder spec.Folder)
}
