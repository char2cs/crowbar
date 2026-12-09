package review

type threadChange func(
	thread Thread,
) (
	next Thread,
	err error,
)
