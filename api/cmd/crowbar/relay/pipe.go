package relay

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
)

const (
	initialRelayBuffer = 64 * 1024
	maxRelayLine       = 8 * 1024 * 1024
)

type relayPipe struct {
	path   string
	token  func() (string, error)
	post   relayPost
	writer *bufio.Writer
	broken sync.Once
}

func runMCPRelay(
	in io.Reader,
	out io.Writer,
	post relayPost,
	path string,
	token func() (string, error),
) error {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 0, initialRelayBuffer), maxRelayLine)
	pipe := &relayPipe{path: path, token: token, post: post, writer: bufio.NewWriter(out)}
	defer pipe.flush()
	for scanner.Scan() {
		pipe.relayLine(scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("mcp: read stdin: %w", err)
	}
	return nil
}

func (p *relayPipe) flush() {
	if err := p.writer.Flush(); err != nil {
		p.reportBroken(err)
	}
}

func (p *relayPipe) relayLine(
	line string,
) {
	line = strings.TrimSpace(line)
	if line == "" {
		return
	}
	tok, err := p.token()
	if err != nil {
		p.writeTransportError(line, err)
		return
	}
	status, raw, err := p.post(p.path, map[string]any{"token": tok, "rpc": json.RawMessage(line)})
	if err != nil {
		p.writeTransportError(line, err)
		return
	}
	if status < 200 || status > 299 {
		p.writeTransportError(line, fmt.Errorf("daemon returned HTTP %d: %s", status, raw))
		return
	}
	var envelope struct {
		Data struct {
			RPC json.RawMessage `json:"rpc"`
		} `json:"data"`
	}
	if json.Unmarshal(raw, &envelope) != nil || len(envelope.Data.RPC) == 0 {
		return
	}
	p.writeLine(envelope.Data.RPC)
}

func (p *relayPipe) writeLine(
	payload []byte,
) {
	if _, err := p.writer.Write(payload); err != nil {
		p.reportBroken(err)
		return
	}
	if err := p.writer.WriteByte('\n'); err != nil {
		p.reportBroken(err)
		return
	}
	if err := p.writer.Flush(); err != nil {
		p.reportBroken(err)
	}
}

func (p *relayPipe) reportBroken(
	err error,
) {
	p.broken.Do(func() {
		fmt.Fprintf(os.Stderr, "crowbar mcp: write reply: %v\n", err)
	})
}

func (p *relayPipe) writeTransportError(
	line string,
	cause error,
) {
	if payload := transportError(line, cause); payload != nil {
		p.writeLine(payload)
	}
}

func transportError(
	line string,
	cause error,
) []byte {
	var request struct {
		ID json.RawMessage `json:"id"`
	}
	id := json.RawMessage("null")
	if err := json.Unmarshal([]byte(line), &request); err == nil {
		if len(request.ID) == 0 {
			return nil
		}
		id = request.ID
	}
	return fmt.Appendf(nil,
		`{"jsonrpc":"2.0","id":%s,"error":{"code":-32603,"message":%q}}`,
		id, "crowbar daemon unreachable: "+cause.Error())
}
