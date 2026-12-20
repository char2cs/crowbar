package wrap

import (
	"context"

	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witfs "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/fs"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget/internal/block"
)

type budgetFs struct {
	witfs.Host
	budget block.Suspender
}

func (fs budgetFs) Read(
	ctx context.Context,
	path string,
	offset uint64,
	length uint32,
) (
	result witabi.Result[[]uint8, wittypes.Error],
	err error,
) {
	defer fs.budget.Suspend(block.FsRead)()
	return fs.Host.Read(ctx, path, offset, length)
}

func (fs budgetFs) Write(
	ctx context.Context,
	path string,
	data []uint8,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	defer fs.budget.Suspend(block.FsWrite)()
	return fs.Host.Write(ctx, path, data)
}
