package pr

type Records interface {
	Load(folder string) (
		record Record,
		found bool,
		err error,
	)
	Save(
		folder string,
		record Record,
	) error
}
