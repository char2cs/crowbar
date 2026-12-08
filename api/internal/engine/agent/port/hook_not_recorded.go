package port

import "errors"

var ErrHookNotRecorded = errors.New("agent: hook acknowledged, not recorded")
