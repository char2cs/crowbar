package prompt

type Homes interface {
	Home() (
		string,
		error,
	)
}
