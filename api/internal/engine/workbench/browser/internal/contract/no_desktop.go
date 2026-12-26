package contract

import "errors"

var ErrNoDesktop = errors.New(
	"browser: the Crowbar desktop app is not connected; browser tools only work while it is running",
)
