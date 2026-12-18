package failure

import "errors"

var ErrWatchLimit = errors.New("watch: the OS has no file watches left")

var ErrAlreadyStarted = errors.New("watch: already started")

var ErrClosed = errors.New("watch: closed")
