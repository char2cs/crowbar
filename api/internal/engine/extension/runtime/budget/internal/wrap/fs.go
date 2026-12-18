package wrap

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget/internal/block"
)

type budgetFs struct {
	wit.Fs
	budget block.Suspender
}

func (fs budgetFs) Read(
	ctx context.Context,
	path string,
	offset uint64,
	length uint32,
) (
	result wit.Result[[]uint8, wit.Error],
	err error,
) {
	defer fs.budget.Suspend(block.FsRead)()
	return fs.Fs.Read(ctx, path, offset, length)
}

func (fs budgetFs) Write(
	ctx context.Context,
	path string,
	data []uint8,
) (
	result wit.Result[wit.Unit, wit.Error],
	err error,
) {
	defer fs.budget.Suspend(block.FsWrite)()
	return fs.Fs.Write(ctx, path, data)
}
