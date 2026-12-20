package exit

type Controller interface {
	Observe(
		fact string,
	)
	Arm(
		request Request,
	)
	Disarm()
}
