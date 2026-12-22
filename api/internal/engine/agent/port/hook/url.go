package hook

type URL interface {
	Read(
		home string,
	) (
		string,
		error,
	)
}
