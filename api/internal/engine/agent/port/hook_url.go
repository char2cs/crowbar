package port

type HookURL interface {
	Read(
		home string,
	) (
		string,
		error,
	)
}
