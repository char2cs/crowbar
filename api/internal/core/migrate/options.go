package migrate

import (
	"errors"
	"log/slog"
	"time"
)

type Options struct {
	Version   string
	Clock     func() time.Time
	FreeBytes FreeBytesFunc
	Log       *slog.Logger
	Explain   func(error) (string, bool)
}

func (o Options) withDefaults() Options {
	if o.Clock == nil {
		o.Clock = time.Now
	}
	if o.FreeBytes == nil {
		o.FreeBytes = freeBytes
	}
	if o.Log == nil {
		o.Log = slog.Default()
	}
	if o.Explain == nil {
		o.Explain = explainNothing
	}
	return o
}

func (o Options) plain(err error) error {
	if words, ok := o.Explain(err); ok {
		return errors.New(words)
	}
	return err
}

func explainNothing(error) (
	string,
	bool,
) {
	return "", false
}
