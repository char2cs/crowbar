package log_test

import (
	"reflect"
	"testing"

	witlog "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/log"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	fakelog "github.com/char2cs/crowbar/extensions/git/internal/fake/log"
	"github.com/char2cs/crowbar/extensions/git/internal/host/log"
	"go.bytecodealliance.org/cm"
)

func levelOf(level witlog.Level) fakelog.LogLevel {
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

func toneNameOf(tone witlog.Tone) string {
	switch tone {
	case types.TonePositive:
		return "positive"
	case types.ToneWarning:
		return "warning"
	case types.ToneNegative:
		return "negative"
	}
	return "neutral"
}

func tableOf(sink *fakelog.Log) log.Imports {
	return log.Imports{
		Write: func(
			level witlog.Level,
			msg string,
		) {
			sink.Write(levelOf(level), msg)
		},
		Status: func(lines cm.List[cm.Tuple[witlog.Tone, string]]) {
			var mapped []fakelog.StatusLine
			for _, line := range lines.Slice() {
				mapped = append(mapped, fakelog.StatusLine{Tone: toneNameOf(line.F0), Text: line.F1})
			}
			sink.Status(mapped)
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
	requireEqual(t, sink.Entries(), []fakelog.LogEntry{
		{Level: fakelog.LevelDebug, Message: "fetched"},
		{Level: fakelog.LevelWarn, Message: "slow"},
	})
}
