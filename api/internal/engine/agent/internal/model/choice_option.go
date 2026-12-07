package model

const (
	ChoiceOptionAnswer = "answer"

	ChoiceOptionAllow = "allow"
	ChoiceOptionDeny  = "deny"

	ChoiceOptionSuggestion = "suggestion"
)

type ChoiceOption struct {
	ID          string
	Kind        string
	Label       string
	Description string
	Reason      bool
}
