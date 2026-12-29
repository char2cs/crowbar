package problem

import (
	"net/http"
	"slices"

	asynxmodels "github.com/char2cs/asynx/models"
)

func Refused(
	err error,
) bool {
	if coded, ok := asCoded(err); ok {
		return coded.Code.refuses()
	}
	if sameNode(err, asynxmodels.ErrNotFound) || sameNode(err, asynxmodels.ErrValidation) {
		return true
	}
	causes := slices.DeleteFunc(slices.Clone(children(err)), isPipelineFailure)
	return len(causes) > 0 && !slices.ContainsFunc(causes, unclear)
}

func isPipelineFailure(
	err error,
) bool {
	return sameNode(err, asynxmodels.ErrPipelineFailed)
}

func unclear(
	err error,
) bool {
	return !Refused(err)
}

func (c Code) refuses() bool {
	return c != RequestOutcomeUncertain && c.Status() < http.StatusInternalServerError
}
