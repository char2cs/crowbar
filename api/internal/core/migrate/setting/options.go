package setting

import (
	"errors"
	"log/slog"
	"time"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/disk"
)

type Options struct {
	Version   string
	Clock     func() time.Time
	FreeBytes disk.FreeBytesFunc
	Log       *slog.Logger
	Explain   func(error) (string, bool)
}

func (o Options) WithDefaults() Options {
	if o.Clock == nil {
		o.Clock = time.Now
	}
	if o.FreeBytes == nil {
		o.FreeBytes = disk.FreeBytes
	}
	if o.Log == nil {
		o.Log = slog.Default()
	}
	if o.Explain == nil {
		o.Explain = explainNothing
	}
	return o
}

func (o Options) Plain(
	err error,
) error {
	if words, ok := o.Explain(err); ok {
		return errors.New(words)
	}
	return err
}

func explainNothing(
	error,
) (
	string,
	bool,
) {
	return "", false
}
