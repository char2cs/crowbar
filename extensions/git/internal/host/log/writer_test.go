package log_test

import (
	"reflect"
	"testing"

	witlog "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/log"
	fakelog "github.com/char2cs/crowbar/extensions/git/internal/fake/log"
	"github.com/char2cs/crowbar/extensions/git/internal/host/log"
)

func levelOf(level witlog.Level) fakelog.Level {
	switch level {
	case witlog.LevelDebug:
		return fakelog.LevelDebug
	case witlog.LevelWarn:
		return fakelog.LevelWarn
	case witlog.LevelError:
		return fakelog.LevelError
	case witlog.LevelInfo:
		return fakelog.LevelInfo
	}
	return fakelog.LevelInfo
}

func tableOf(sink *fakelog.Log) log.Imports {
	return log.Imports{
		Write: func(
			level witlog.Level,
			msg string,
		) {
			sink.Write(levelOf(level), msg)
		},
	}
}

func requireEqual[T any](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestWriterWritesAtTheMatchingLevel(t *testing.T) {
	sink := fakelog.NewLog()
	writer := log.NewWriter(tableOf(sink))
	writer.Debug("fetched")
	writer.Warn("slow")
	requireEqual(t, sink.Entries(), []fakelog.Entry{
		{Level: fakelog.LevelDebug, Message: "fetched"},
		{Level: fakelog.LevelWarn, Message: "slow"},
	})
}
