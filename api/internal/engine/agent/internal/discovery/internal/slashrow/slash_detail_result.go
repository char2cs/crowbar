package slashrow

type SlashDetailResult struct {
	Candidates []SlashCandidate
	Warning    string
	Err        error
}
