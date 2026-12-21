package folderargument

import "strings"

func CleanLabel(
	label string,
) (
	clean string,
	err error,
) {
	clean = strings.TrimSpace(label)
	if clean == "" {
		return "", ErrLabelRequired
	}
	return clean, nil
}

func RequireSpaceAndID(
	space string,
	id string,
) error {
	if space == "" {
		return ErrSpaceRequired
	}
	if id == "" {
		return ErrIDRequired
	}
	return nil
}

func RequireSpaceAndIndex(
	space string,
	index int,
) error {
	if space == "" {
		return ErrSpaceRequired
	}
	if index < 0 {
		return ErrIndexInvalid
	}
	return nil
}
