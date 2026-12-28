package crash

type Record interface {
	Called()

	Denied()

	TimedOut()

	Limited(
		limit Limit,
	)

	Crashed()

	Started()

	StartFailed(
		reason string,
	) (
		crashed bool,
	)

	JobDone(
		job string,
	)

	JobFailed(
		job string,
		reason string,
	) (
		stopped bool,
	)

	Stopped(
		job string,
	) bool

	Restart()

	Status() Status
}
