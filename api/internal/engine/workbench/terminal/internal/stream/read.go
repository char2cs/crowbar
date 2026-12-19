package stream

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/palette"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/theme"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/wire"
)

func (st *Stream) readPump(
	ctx context.Context,
	reader wire.Reader,
	s *session.Session,
) {
	for {
		_, raw, err := reader.ReadMessage()
		if err != nil {
			return
		}
		var message wire.Input
		if json.Unmarshal(raw, &message) != nil {
			continue
		}
		st.dispatch(ctx, s, message)
	}
}

func (st *Stream) dispatch(
	ctx context.Context,
	s *session.Session,
	message wire.Input,
) {
	var err error
	switch message.Type {
	case wire.ResizeType:
		err = s.Resize(message.Cols, message.Rows)
	case wire.ThemeType:
		err = st.applyTheme(ctx, s, message)
	default:
		err = s.Write([]byte(message.Data))
	}
	if err != nil {
		slog.Warn("terminal: input dropped", "session", s.ID(), "type", message.Type, "err", err)
	}
}

func (st *Stream) applyTheme(
	ctx context.Context,
	s *session.Session,
	message wire.Input,
) error {
	hostErr := st.themer.Set(ctx, palette.Theme{Background: message.Bg, Foreground: message.Fg})
	sessionErr := s.SetTheme(palette.ParseHex(message.Bg), palette.ParseHex(message.Fg), modeOf(message))
	return errors.Join(hostErr, sessionErr)
}

func modeOf(
	message wire.Input,
) theme.Mode {
	if message.Dark {
		return theme.Dark
	}
	return theme.Light
}
