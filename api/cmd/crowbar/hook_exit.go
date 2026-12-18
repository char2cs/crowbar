package main

type hookExit interface {
	observe(
		fact string,
	)
	arm(
		request exitRequest,
	)
	disarm()
}
