package fault

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"time"
)

const (
	unixNetwork   = "unix"
	advanceOp     = "clock.advance"
	statusOK      = "ok"
	advanceFrame  = 1
	minAdvance    = time.Millisecond
	driverTimeout = 10 * time.Second
	frameTerminus = '\n'
)

var (
	ErrAdvanceTooSmall = errors.New("fault: clock.advance needs at least one millisecond")
	ErrClockRefused    = errors.New("fault: the shell refused clock.advance")
)

type ShellClock struct {
	socket string
}

func NewShellClock(
	socket string,
) ShellClock {
	return ShellClock{socket: socket}
}

func (c ShellClock) Advance(
	ctx context.Context,
	by time.Duration,
) (
	err error,
) {
	if by < minAdvance {
		return fmt.Errorf("advance %s: %w", by, ErrAdvanceTooSmall)
	}
	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, unixNetwork, c.socket)
	if err != nil {
		return fmt.Errorf("advance: dial driver: %w", err)
	}
	defer func() { err = errors.Join(err, expectedClose(conn.Close())) }()
	if err = conn.SetDeadline(replyDeadline(ctx)); err != nil {
		return fmt.Errorf("advance: set deadline: %w", err)
	}
	request := clockRequest{ID: advanceFrame, Op: advanceOp, Millis: by.Milliseconds()}
	if err = json.NewEncoder(conn).Encode(request); err != nil {
		return fmt.Errorf("advance: send: %w", err)
	}
	line, err := bufio.NewReader(conn).ReadBytes(frameTerminus)
	if err != nil {
		return fmt.Errorf("advance: read reply: %w", err)
	}
	return readReply(line)
}

func replyDeadline(
	ctx context.Context,
) time.Time {
	if deadline, bounded := ctx.Deadline(); bounded {
		return deadline
	}
	return time.Now().Add(driverTimeout)
}

func readReply(
	line []byte,
) error {
	var reply clockReply
	if err := json.Unmarshal(line, &reply); err != nil {
		return fmt.Errorf("advance: parse reply: %w", err)
	}
	if reply.Status != statusOK {
		return fmt.Errorf("advance: %q: %w", reply.Message, ErrClockRefused)
	}
	return nil
}
