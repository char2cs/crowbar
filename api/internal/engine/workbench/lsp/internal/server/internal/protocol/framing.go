package protocol

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const (
	contentLengthHeader = "Content-Length"
	notContentLength    = -1
)

func WriteMessage(
	writer io.Writer,
	payload []byte,
) error {
	header := fmt.Sprintf("%s: %d\r\n\r\n", contentLengthHeader, len(payload))
	if _, err := io.WriteString(writer, header); err != nil {
		return fmt.Errorf("framing: write header: %w", err)
	}
	if _, err := writer.Write(payload); err != nil {
		return fmt.Errorf("framing: write payload: %w", err)
	}
	return nil
}

func ReadMessage(
	reader *bufio.Reader,
) (
	payload []byte,
	err error,
) {
	contentLength, err := parseHeaders(reader)
	if err != nil {
		return nil, err
	}
	payload = make([]byte, contentLength)
	if _, err = io.ReadFull(reader, payload); err != nil {
		return nil, err
	}
	return payload, nil
}

func parseHeaders(
	reader *bufio.Reader,
) (
	int,
	error,
) {
	contentLength := notContentLength
	linesRead := 0
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return 0, headerReadError(err, linesRead)
		}
		linesRead++
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			break
		}
		n, err := parseHeaderLine(line)
		if err != nil {
			return 0, err
		}
		if n != notContentLength {
			contentLength = n
		}
	}
	if contentLength == notContentLength {
		return 0, fmt.Errorf("framing: missing %s header", contentLengthHeader)
	}
	return contentLength, nil
}

func headerReadError(
	err error,
	linesRead int,
) error {
	if linesRead == 0 {
		return err
	}
	return fmt.Errorf("framing: read header: %w", err)
}

func parseHeaderLine(
	line string,
) (
	int,
	error,
) {
	idx := strings.IndexByte(line, ':')
	if idx < 0 {
		return 0, fmt.Errorf("framing: malformed header line: %q", line)
	}
	key := strings.TrimSpace(line[:idx])
	value := strings.TrimSpace(line[idx+1:])
	if !strings.EqualFold(key, contentLengthHeader) {
		return notContentLength, nil
	}
	n, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("framing: invalid %s value %q: %w", contentLengthHeader, value, err)
	}
	if n < 0 {
		return 0, fmt.Errorf("framing: negative %s: %d", contentLengthHeader, n)
	}
	return n, nil
}
