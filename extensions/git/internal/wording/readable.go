package wording

import "github.com/char2cs/crowbar/extensions/guest/problem"

func Readable(err error) string {
	return problem.Readable(err, problem.Words{TimedOut: timedOut, Unexplained: unexplained})
}
