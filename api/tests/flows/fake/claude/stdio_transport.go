package main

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
	server MCPServer,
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

func (s *stdioTransport) exchange(
	ctx context.Context,
	id int,
	message rpcMessage,
) (
	reply rpcReply,
	err error,
) {
	if err = s.write(message); err != nil {
		return rpcReply{}, err
	}
	stop := context.AfterFunc(ctx, s.interrupt)
	defer stop()
	for s.replies.Scan() {
		if json.Unmarshal(s.replies.Bytes(), &reply) != nil {
			continue
		}
		if reply.ID != nil && *reply.ID == id {
			return reply, nil
		}
	}
	return rpcReply{}, errors.Join(ErrNoReply, s.replies.Err(), ctx.Err())
}

func (s *stdioTransport) notify(
	_ context.Context,
	message rpcMessage,
) error {
	return s.write(message)
}

func (s *stdioTransport) close() error {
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

func (s *stdioTransport) interrupt() {
	err := s.kill()
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.failure = errors.Join(s.failure, err)
}

func (s *stdioTransport) write(
	message rpcMessage,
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
