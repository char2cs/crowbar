package variant

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

var ErrNoRepetition = errors.New("variant: repeat count must be at least one")

type Job struct {
	Case       Case
	Scenario   scenario.Scenario
	Repetition int
}

func Repeat(
	jobs []Job,
	times int,
) (
	repeated []Job,
	err error,
) {
	if times < 1 {
		return nil, fmt.Errorf("repeat %d times: %w", times, ErrNoRepetition)
	}
	for repetition := 1; repetition <= times; repetition++ {
		for _, job := range jobs {
			job.Repetition = repetition
			repeated = append(repeated, job)
		}
	}
	return repeated, nil
}
