package folder

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

const userOwnerName = "user"

type Owner struct {
	extension extension.ID
}

func UserOwner() Owner {
	return Owner{}
}

func ExtensionOwner(
	extensionID extension.ID,
) Owner {
	return Owner{extension: extensionID}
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
	extensionID, err := extension.NewID(raw)
	if err != nil {
		return Owner{}, fmt.Errorf("folder: owner %q: %w", raw, err)
	}
	return ExtensionOwner(extensionID), nil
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
