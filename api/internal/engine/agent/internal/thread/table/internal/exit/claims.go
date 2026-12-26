package exit

type Claims[X any] interface {
	NoteExit(
		runnerID string,
		outcome X,
	)
	ClaimExit(
		runnerID string,
	) (
		claim Claim[X],
		ok bool,
	)
	ExitAll(
		cause string,
	)
}
