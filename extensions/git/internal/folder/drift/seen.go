package drift

type Seen interface {
	Load(repository string) (
		marks map[string]string,
		err error,
	)
	Save(
		repository string,
		marks map[string]string,
	) error
}
