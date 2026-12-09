package branchimport

type Allocator interface {
	AllocatePath(
		space string,
		hint string,
	) (
		path string,
		err error,
	)
}
