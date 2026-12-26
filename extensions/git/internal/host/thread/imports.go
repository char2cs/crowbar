package thread

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	witthreads "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/threads"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
)

type Imports struct {
	Release handover.Release
	Create  func(spec types.ThreadSpec) cm.Result[witthreads.ErrorShape, string, types.Error]
	List    func(folder types.FolderKey) cm.Result[witthreads.ErrorShape, cm.List[types.ThreadInfo], types.Error]
	Move    func(
		id string,
		folder types.FolderKey,
		prepare cm.Option[string],
		prepareValues cm.Option[types.JSON],
	) cm.Result[types.Error, struct{}, types.Error]
	Get  func(id string) cm.Result[witthreads.ThreadInfoShape, types.ThreadInfo, types.Error]
	Post func(
		id string,
		text string,
	) cm.Result[types.Error, struct{}, types.Error]
	Delete func(id string) cm.Result[types.Error, struct{}, types.Error]
}
