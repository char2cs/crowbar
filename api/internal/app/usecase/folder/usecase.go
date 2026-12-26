package folder

import (
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/arrangement"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/reading"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/writing"
)

type Usecase struct {
	Reader   reading.Reader
	Writer   writing.Writer
	Arranger arrangement.Arranger
}
