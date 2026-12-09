package discard

type Request struct {
	Space      string
	Key        string
	Consent    Consent
	RetryState string
	DropBranch bool
}

func (r Request) dropKey() string {
	if r.DropBranch {
		return r.Key
	}
	return ""
}

func (r Request) unchecked() bool {
	return r.Consent == ConsentDiscard || isChecked(r.RetryState)
}
