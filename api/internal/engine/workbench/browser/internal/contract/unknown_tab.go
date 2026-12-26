package contract

import "errors"

var ErrUnknownTab = errors.New("browser: no such tab in this chat; list the tabs with browser_tabs")
