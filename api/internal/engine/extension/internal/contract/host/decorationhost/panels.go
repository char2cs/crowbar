package decorationhost

import "github.com/char2cs/crowbar/api/internal/domain"

type Panels interface {
	Owns(
		owner domain.ExtensionID,
		panel string,
	) bool
}
