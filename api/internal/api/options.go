package api

import (
	"io/fs"
	"time"

	"github.com/char2cs/crowbar/api/internal/api/middleware/idempotency"
	"github.com/char2cs/crowbar/api/internal/api/route/system/catalogue"
	"github.com/char2cs/crowbar/api/internal/api/route/system/exposure"
	"github.com/char2cs/crowbar/api/internal/api/route/system/health"
	"github.com/char2cs/crowbar/api/internal/core/logring"
	"github.com/char2cs/crowbar/api/internal/core/perf"
)

type Options struct {
	Exposure           exposure.Access
	Catalogue          catalogue.Source
	DeadLetters        health.DeadLetters
	Idempotency        idempotency.Store
	Logs               logring.Ring
	Perf               *perf.Ring
	StaticFS           fs.FS
	PreAuthReadTimeout time.Duration
	Home               string
	Version            string
	Now                func() time.Time
}
