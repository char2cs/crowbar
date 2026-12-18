package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/rpc"
)

const (
	launchShell  = "sh"
	shellFlag    = "-c"
	launchScript = `exec "$@"`
)

type stdioTransport struct {
	mutex   sync.Mutex
	failure error
	name    string
	input   io.WriteCloser
	replies *bufio.Scanner
	kill    func() error
	reap    func() error
}

func newStdioTransport(
	name string,
	input io.WriteCloser,
	output io.Reader,
	kill func() error,
	reap func() error,
) *stdioTransport {
	replies := bufio.NewScanner(output)
	replies.Buffer(nil, maxEventBytes)
	return &stdioTransport{name: name, input: input, replies: replies, kill: kill, reap: reap}
}

func startStdio(
	ctx context.Context,
	name string,
	server rpc.MCPServer,
) (
	transport *stdioTransport,
	err error,
) {
	command := exec.CommandContext(context.WithoutCancel(ctx), launchShell, shellFlag, launchScript)
	command.Args = append(command.Args, name, server.Command)
	command.Args = append(command.Args, server.Args...)
	command.Stderr = os.Stderr
	input, err := command.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("start %s: %w", name, err)
	}
	output, err := command.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("start %s: %w", name, err)
	}
	if err = command.Start(); err != nil {
		return nil, fmt.Errorf("start %s: %w", name, err)
	}
	return newStdioTransport(name, input, output, command.Process.Kill, command.Wait), nil
}

func (s *stdioTransport) Exchange(
	ctx context.Context,
	id int,
	message rpc.RpcMessage,
) (
	reply rpc.RpcReply,
	err error,
) {
	if err = s.Write(message); err != nil {
		return rpc.RpcReply{}, err
	}
	stop := context.AfterFunc(ctx, s.Interrupt)
	defer stop()
	for s.replies.Scan() {
		if json.Unmarshal(s.replies.Bytes(), &reply) != nil {
			continue
		}
		if reply.ID != nil && *reply.ID == id {
			return reply, nil
		}
	}
	return rpc.RpcReply{}, errors.Join(ErrNoReply, s.replies.Err(), ctx.Err())
}

func (s *stdioTransport) Notify(
	_ context.Context,
	message rpc.RpcMessage,
) error {
	return s.Write(message)
}

func (s *stdioTransport) Close() error {
	closeErr := s.input.Close()
	killErr := s.kill()
	var exited *exec.ExitError
	reapErr := s.reap()
	if errors.As(reapErr, &exited) {
		reapErr = nil
	}
	if errors.Is(killErr, os.ErrProcessDone) {
		killErr = nil
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return errors.Join(closeErr, killErr, reapErr, s.failure)
}

func (s *stdioTransport) Interrupt() {
	err := s.kill()
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.failure = errors.Join(s.failure, err)
}

func (s *stdioTransport) Write(
	message rpc.RpcMessage,
) error {
	line, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("send to %s: %w", s.name, err)
	}
	if _, err = s.input.Write(append(line, '\n')); err != nil {
		return fmt.Errorf("send to %s: %w", s.name, err)
	}
	return nil
}
