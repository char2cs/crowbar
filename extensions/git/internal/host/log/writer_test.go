package log_test

import (
	"reflect"
	"testing"

	witlog "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/log"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/host/log"
	"go.bytecodealliance.org/cm"
)

func levelOf(level witlog.Level) fake.LogLevel {
	switch level {
	case witlog.LevelDebug:
		return fake.LevelDebug
	case witlog.LevelWarn:
		return fake.LevelWarn
	case witlog.LevelError:
		return fake.LevelError
	case witlog.LevelInfo:
		return fake.LevelInfo
	}
	return fake.LevelInfo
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

func tableOf(sink *fake.Log) log.Imports {
	return log.Imports{
		Write: func(
			level witlog.Level,
			msg string,
		) {
			sink.Write(levelOf(level), msg)
		},
		Status: func(lines cm.List[cm.Tuple[witlog.Tone, string]]) {
			var mapped []fake.StatusLine
			for _, line := range lines.Slice() {
				mapped = append(mapped, fake.StatusLine{Tone: toneNameOf(line.F0), Text: line.F1})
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
	sink := fake.NewLog()
	writer := log.NewWriter(tableOf(sink))
	writer.Debug("fetched")
	writer.Warn("slow")
	requireEqual(t, sink.Entries(), []fake.LogEntry{
		{Level: fake.LevelDebug, Message: "fetched"},
		{Level: fake.LevelWarn, Message: "slow"},
	})
}
