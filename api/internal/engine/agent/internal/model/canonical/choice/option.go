package choice

const (
	OptionAnswer = "answer"

	OptionAllow = "allow"
	OptionDeny  = "deny"

	OptionSuggestion = "suggestion"
)

type Option struct {
	ID          string
	Kind        string
	Label       string
	Description string
	Reason      bool
}
