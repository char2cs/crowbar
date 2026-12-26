package operation

import (
	"github.com/char2cs/crowbar/api/internal/app/usecase/operation/controlling"
	"github.com/char2cs/crowbar/api/internal/app/usecase/operation/dismissal"
	"github.com/char2cs/crowbar/api/internal/app/usecase/operation/reading"
)

type Usecase struct {
	Reader     reading.Reader
	Controller controlling.Controller
	Dismisser  dismissal.Dismisser
}
