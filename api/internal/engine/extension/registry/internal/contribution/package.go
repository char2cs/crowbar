package contribution

import "github.com/char2cs/crowbar/api/internal/domain"

type Package interface {
	Manifest(
		id domain.ExtensionID,
	) (
		[]byte,
		error,
	)
	File(
		id domain.ExtensionID,
		name string,
	) (
		[]byte,
		error,
	)
}
