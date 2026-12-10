package session

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"os"
	"os/exec"
	"slices"

	"github.com/creack/pty"

	"github.com/char2cs/crowbar/api/internal/core/safego"
)

const (
	defaultCols            = 80
	defaultRows            = 24
	defaultScrollbackLines = 10000
	minWindowDimension     = 1
	responseReplyBufDepth  = 64
	blobHeaderScan         = "CRWB1 %d %d %d %d"
	blobHeaderLine         = blobHeaderScan + "\n"
	blobHeaderFields       = 4
	replyWriterName        = "terminal.session.replyWriter"
)

func applyBirthTheme(
	screen Screen,
	p spawnParams,
) {
	noTheme := p.ThemeBg == nil && p.ThemeFg == nil
	if !screen.live() || noTheme {
		return
	}
	if themed, ok := screen.Input.(ThemeAware); ok {
		themed.SetDefaultColors(p.ThemeBg, p.ThemeFg)
	}
}

func (s *Session) spawn(
	name string,
	args []string,
	env []string,
	p spawnParams,
) error {
	var redraw []byte
	s.cols, s.rows, s.scrollback, redraw = resolveBirth(p)

	cmd, err := command(name, args, s.cwd, env)
	if err != nil {
		return err
	}
	ptmx, err := startPTY(cmd, s.cols, s.rows)
	if err != nil {
		return err
	}

	s.model, s.serializer = s.renderer.NewScreen(s.cols, s.rows, s.scrollback)
	if len(redraw) > 0 {
		s.model.Write(redraw)
	}
	applyBirthTheme(s.model, p)

	s.ptmx = ptmx
	s.cmd = cmd
	if len(redraw) == 0 {
		s.latchForeground()
	}
	s.startResponseSink(s.ptmx)

	s.loops.Add(1)
	go s.pump()
	return nil
}

func command(
	name string,
	args []string,
	dir string,
	env []string,
) (
	*exec.Cmd,
	error,
) {
	path, err := exec.LookPath(name)
	if err != nil {
		return nil, fmt.Errorf("session: lookup %s: %w", name, err)
	}
	return &exec.Cmd{Path: path, Args: slices.Concat([]string{name}, args), Dir: dir, Env: env}, nil
}

func startPTY(
	cmd *exec.Cmd,
	cols int,
	rows int,
) (
	*os.File,
	error,
) {
	blocking, err := pty.Start(cmd)
	if err != nil {
		return nil, fmt.Errorf("session: pty start: %w", err)
	}
	ptmx, err := pollablePTY(blocking)
	if err != nil {
		return nil, abortStart(cmd, err)
	}
	if err := setWinsize(ptmx, winDim(cols), winDim(rows)); err != nil {
		closePTY(ptmx)
		return nil, abortStart(cmd, err)
	}
	return ptmx, nil
}

func abortStart(
	cmd *exec.Cmd,
	cause error,
) error {
	killErr := killSignal(cmd.Process)
	if killErr == nil {
		reap(cmd)
	}
	return errors.Join(fmt.Errorf("session: size pty: %w", cause), killErr)
}

func (s *Session) startResponseSink(
	ptmx *os.File,
) {
	replyCh := make(chan []byte, responseReplyBufDepth)
	s.loops.Add(1)
	safego.Go(replyWriterName, func() {
		defer s.loops.Done()
		s.writeReplies(ptmx, replyCh)
	})
	s.replySink = func(reply []byte) {
		select {
		case replyCh <- reply:
		default:
		}
	}
	s.model.SetResponseSink(s.replySink)
}

func (s *Session) writeReplies(
	ptmx *os.File,
	replies <-chan []byte,
) {
	for {
		select {
		case reply := <-replies:
			s.deliverReply(ptmx, reply)
		case <-s.done:
			return
		}
	}
}

func (s *Session) deliverReply(
	ptmx *os.File,
	reply []byte,
) {
	if _, err := ptmx.Write(reply); err != nil {
		slog.Warn("terminal: device-query reply not delivered", "session", s.id, "err", err)
	}
}

func resolveBirth(
	p spawnParams,
) (
	cols int,
	rows int,
	sbLines int,
	redraw []byte,
) {
	if p.Blob != nil {
		hc, hr, hsb, body := parseBlob(p.Blob)
		return resolveCols(hc), resolveRows(hr), resolveScrollback(hsb), body
	}
	return resolveCols(p.Cols), resolveRows(p.Rows), resolveScrollback(p.ScrollbackLines), nil
}

func winDim(n int) uint16 {
	if n < minWindowDimension {
		return minWindowDimension
	}
	if n > math.MaxUint16 {
		return math.MaxUint16
	}
	return uint16(n)
}

func resolveCols(
	c int,
) int {
	if c <= 0 {
		return defaultCols
	}
	return min(c, math.MaxUint16)
}

func resolveRows(
	r int,
) int {
	if r <= 0 {
		return defaultRows
	}
	return min(r, math.MaxUint16)
}

func resolveScrollback(
	n int,
) int {
	if n <= 0 {
		return defaultScrollbackLines
	}
	return n
}

func parseBlob(
	blob []byte,
) (
	cols int,
	rows int,
	scrollbackLines int,
	body []byte,
) {
	nl := bytes.IndexByte(blob, '\n')
	if nl < 0 {
		return 0, 0, 0, nil
	}
	var alt int
	n, err := fmt.Sscanf(string(blob[:nl]), blobHeaderScan, &cols, &rows, &alt, &scrollbackLines)
	if err != nil || n != blobHeaderFields {
		return 0, 0, 0, nil
	}
	return cols, rows, scrollbackLines, blob[nl+1:]
}
