package discard

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

func (s *Service) workAtRiskAction(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	values, err := decodeValues[folderValues](raw)
	if err != nil {
		return answer.ActionResult{}, err
	}
	answerValue, err := s.Answer(CountRequest{
		Space:      call.SpaceID,
		Key:        values.Folder,
		DropBranch: values.DropBranch,
	})
	if err != nil {
		return answer.ActionResult{}, actionError(err)
	}
	return encoded(answerValue)
}

func (s *Service) folderLabelAction(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	values, err := decodeValues[folderValues](raw)
	if err != nil {
		return answer.ActionResult{}, err
	}
	label, err := s.Label(call.SpaceID, values.Folder)
	if err != nil {
		return answer.ActionResult{}, actionError(err)
	}
	return encoded(label)
}

func encoded(value any) (
	result answer.ActionResult,
	err error,
) {
	reply, err := encodeValue(value)
	if err != nil {
		return answer.ActionResult{}, err
	}
	return answer.ActionResult{Value: reply}, nil
}
