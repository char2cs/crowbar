package migrate

type ledgerImage struct {
	view   ledgerView
	size   int64
	intact int64
	absent bool
}
