package folder

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
)

const userOwnerName = "user"

type Owner struct {
	extension domain.ExtensionID
}

func UserOwner() Owner {
	return Owner{}
}

func ExtensionOwner(
	extension domain.ExtensionID,
) Owner {
	return Owner{extension: extension}
}

func ParseOwner(
	raw string,
) (
	owner Owner,
	err error,
) {
	if raw == userOwnerName {
		return UserOwner(), nil
	}
	extension, err := domain.NewExtensionID(raw)
	if err != nil {
		return Owner{}, fmt.Errorf("folder: owner %q: %w", raw, err)
	}
	return ExtensionOwner(extension), nil
}

func (o Owner) IsUser() bool {
	return o.extension == ""
}

func (o Owner) String() string {
	if o.IsUser() {
		return userOwnerName
	}
	return o.extension.String()
}
