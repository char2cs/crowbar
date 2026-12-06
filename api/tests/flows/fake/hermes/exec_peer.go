package hermesfake

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
)

const (
	scanInitialBuffer = 64 * 1024
	scanMaxLine       = 8 * 1024 * 1024
)

var ErrPeerClosed = errors.New("hermes: relay process closed its output")

type execPeer struct {
	cmd   *exec.Cmd
	stdin io.WriteCloser
	lines chan []byte
}

func ExecSpawn(
	_ context.Context,
	server Server,
) (
	peer Peer,
	err error,
) {
	path, err := exec.LookPath(server.Command)
	if err != nil {
		return nil, fmt.Errorf("spawn relay %s: %w", server.Name, err)
	}
	cmd := &exec.Cmd{Path: path, Args: append([]string{server.Command}, server.Args...), Env: os.Environ()}
	for _, variable := range server.Env {
		cmd.Env = append(cmd.Env, variable.Name+"="+variable.Value)
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("spawn relay %s: stdin: %w", server.Name, err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("spawn relay %s: stdout: %w", server.Name, err)
	}
	if err = cmd.Start(); err != nil {
		return nil, fmt.Errorf("spawn relay %s: %w", server.Name, err)
	}
	started := &execPeer{cmd: cmd, stdin: stdin, lines: make(chan []byte)}
	go started.pump(stdout)
	return started, nil
}

func (p *execPeer) pump(stdout io.Reader) {
	defer close(p.lines)
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 0, scanInitialBuffer), scanMaxLine)
	for scanner.Scan() {
		p.lines <- append([]byte(nil), scanner.Bytes()...)
	}
}

func (p *execPeer) Send(line []byte) error {
	if _, err := p.stdin.Write(append(line, '\n')); err != nil {
		return fmt.Errorf("send to relay: %w", err)
	}
	return nil
}

func (p *execPeer) Receive(ctx context.Context) (
	line []byte,
	err error,
) {
	select {
	case received, open := <-p.lines:
		if !open {
			return nil, ErrPeerClosed
		}
		return received, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (p *execPeer) Close() error {
	closeErr := p.stdin.Close()
	killErr := p.cmd.Process.Kill()
	if errors.Is(killErr, os.ErrProcessDone) {
		killErr = nil
	}
	for range p.lines {
	}
	waitErr := p.cmd.Wait()
	var exited *exec.ExitError
	if errors.As(waitErr, &exited) {
		waitErr = nil
	}
	return errors.Join(closeErr, killErr, waitErr)
}
