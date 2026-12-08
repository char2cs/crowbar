package contract

import "github.com/char2cs/crowbar/api/internal/domain"

type DecorationsPanels interface {
	Owns(
		owner domain.ExtensionID,
		panel string,
	) bool
}
