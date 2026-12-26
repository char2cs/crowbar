package request

type Request struct {
	Space      string
	Key        string
	Consent    Consent
	RetryState string
	DropBranch bool
}

func (r Request) DropKey() string {
	if r.DropBranch {
		return r.Key
	}
	return ""
}

func (r Request) Unchecked() bool {
	return r.Consent == ConsentDiscard || isChecked(r.RetryState)
}
