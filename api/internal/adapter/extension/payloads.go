package extension

type payloads interface {
	Naming() func()
	Put(
		data []byte,
	) (
		string,
		error,
	)
	Get(
		ref string,
	) (
		[]byte,
		error,
	)
}
