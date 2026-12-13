package operation

import "encoding/json"

type HoldRequest struct {
	ID            string
	Action        string
	Space         string
	Folder        string
	Values        json.RawMessage
	Consent       DeleteConsent
	ResumeConsent DeleteConsent
}
