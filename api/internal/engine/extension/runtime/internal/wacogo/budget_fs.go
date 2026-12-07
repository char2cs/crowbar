package wacogo

import "context"

type budgetFs struct {
	Fs
	budget *Budget
}

func (fs budgetFs) Read(
	ctx context.Context,
	path string,
	offset uint64,
	length uint32,
) (
	result Result[[]uint8, Error],
	err error,
) {
	defer fs.budget.Suspend(importFsRead)()
	return fs.Fs.Read(ctx, path, offset, length)
}

func (fs budgetFs) Write(
	ctx context.Context,
	path string,
	data []uint8,
) (
	result Result[Unit, Error],
	err error,
) {
	defer fs.budget.Suspend(importFsWrite)()
	return fs.Fs.Write(ctx, path, data)
}
