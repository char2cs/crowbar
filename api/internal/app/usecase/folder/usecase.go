package folder

import (
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/arrange"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/read"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/write"
)

type Usecase struct {
	Reader   read.Reader
	Writer   write.Writer
	Arranger arrange.Arranger
}
