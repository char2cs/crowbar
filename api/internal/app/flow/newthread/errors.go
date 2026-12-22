package newthread

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/creation"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/placement"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/retrial"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/retrieval"
)

var (
	ErrUndeclaredSubmit = creation.ErrUndeclaredSubmit
	ErrNotPlaced        = request.ErrNotPlaced
	ErrUnknownFolder    = request.ErrUnknownFolder
	ErrNoIntent         = request.ErrNoIntent
	ErrFolderNotReady   = placement.ErrFolderNotReady
	ErrNoFooter         = retrieval.ErrNoFooter
	ErrNotRetryable     = retrial.ErrNotRetryable
)
