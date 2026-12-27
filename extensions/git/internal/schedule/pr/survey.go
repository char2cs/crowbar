package pr

import "slices"

type Survey struct {
	Protected []string
	Open      []PullRequest
	Answered  bool
}

func (s Survey) Of(branch string) (answer Answer) {
	answer.Protected = slices.Contains(s.Protected, branch)
	at := slices.IndexFunc(s.Open, func(open PullRequest) bool { return open.Head == branch })
	if at >= 0 {
		answer.Pull, answer.Answered = &s.Open[at], true
	}
	return answer
}
