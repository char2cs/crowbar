package repoimport

type Branches interface {
	HasLocalBranch(
		repo string,
		branch string,
	) (
		exists bool,
		err error,
	)
	HasTrackingBranch(
		repo string,
		branch string,
	) (
		exists bool,
		err error,
	)
}
