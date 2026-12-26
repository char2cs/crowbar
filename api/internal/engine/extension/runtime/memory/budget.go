package memory

type Budget interface {
	Admit(instanceLimit uint64) (
		account Account,
		err error,
	)
	Stats() (stats Stats)
}
