package discard

import "github.com/char2cs/crowbar/extensions/git/internal/guest"

func (s *Service) workAtRiskAction(
	call guest.Call,
	raw string,
) (
	result guest.ActionResult,
	err error,
) {
	values, err := decodeValues[folderValues](raw)
	if err != nil {
		return guest.ActionResult{}, err
	}
	answer, err := s.Answer(CountRequest{
		Space:      call.SpaceID,
		Key:        values.Folder,
		DropBranch: values.DropBranch,
	})
	if err != nil {
		return guest.ActionResult{}, actionError(err)
	}
	return encoded(answer)
}

func (s *Service) folderLabelAction(
	call guest.Call,
	raw string,
) (
	result guest.ActionResult,
	err error,
) {
	values, err := decodeValues[folderValues](raw)
	if err != nil {
		return guest.ActionResult{}, err
	}
	label, err := s.Label(call.SpaceID, values.Folder)
	if err != nil {
		return guest.ActionResult{}, actionError(err)
	}
	return encoded(label)
}

func encoded(value any) (
	result guest.ActionResult,
	err error,
) {
	reply, err := encodeValue(value)
	if err != nil {
		return guest.ActionResult{}, err
	}
	return guest.ActionResult{Value: reply}, nil
}
