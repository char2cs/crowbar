package surface

import (
	witlog "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/log"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	fakelog "github.com/char2cs/crowbar/extensions/git/internal/fake/log"
	"github.com/char2cs/crowbar/extensions/git/internal/host/log"
	"go.bytecodealliance.org/cm"
)

func tlogLevelOf(level witlog.Level) fakelog.LogLevel {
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

func tlogToneNameOf(tone witlog.Tone) string {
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

func LogTable(sink *fakelog.Log) log.Imports {
	return log.Imports{
		Write: func(
			level witlog.Level,
			msg string,
		) {
			sink.Write(tlogLevelOf(level), msg)
		},
		Status: func(lines cm.List[cm.Tuple[witlog.Tone, string]]) {
			var mapped []fakelog.StatusLine
			for _, line := range lines.Slice() {
				mapped = append(mapped, fakelog.StatusLine{Tone: tlogToneNameOf(line.F0), Text: line.F1})
			}
			sink.Status(mapped)
		},
	}
}
