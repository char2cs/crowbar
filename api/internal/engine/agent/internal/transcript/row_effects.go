package transcript

type RowEffects struct {
	Reply   []byte
	HoldAsk string
	Live    *RowDraftDelta
	Ended   string
	Title   string
	Unbound string
	Bound   string
}
