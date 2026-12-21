package record

type Ledger interface {
	Load(owner string) (
		current Record,
		err error,
	)
	Update(
		owner string,
		change func(Record) Record,
	) (
		next Record,
		err error,
	)
}
