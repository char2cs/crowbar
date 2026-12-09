package model

import "github.com/char2cs/crowbar/api/internal/domain/problem"

type Problem = problem.Problem

func ProblemOf(
	err error,
) Problem {
	return problem.Of(err)
}
