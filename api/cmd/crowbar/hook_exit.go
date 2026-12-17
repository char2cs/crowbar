package main

type hookExit interface {
	observe(
		fact string,
	)
	armAtCommit(
		n int64,
	)
	armAtFact(
		fact string,
	)
	disarm()
}
