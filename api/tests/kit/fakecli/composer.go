//go:build integration

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/rivo/uniseg"
)

const (
	pasteStart    = "\x1b[200~"
	pasteEnd      = "\x1b[201~"
	composerRow   = 3
	defaultPrefix = "> "
)

type composer struct {
	out         io.Writer
	submitted   string
	interrupted string
	prefix      string
	ghost       string
	busy        bool
	caretHome   bool
	pasteOnly   bool
	draft       string
	inPaste     bool
	unprocessed string
}

func composerFromEnv(out io.Writer, dir, seg string) *composer {
	prefix := os.Getenv("FAKECLI_COMPOSER_PREFIX")
	if prefix == "" {
		prefix = defaultPrefix
	}
	return &composer{
		out:         out,
		submitted:   filepath.Join(dir, seg+".submitted"),
		interrupted: filepath.Join(dir, seg+".interrupted"),
		prefix:      prefix,
		ghost:       os.Getenv("FAKECLI_COMPOSER_GHOST"),
		busy:        os.Getenv("FAKECLI_COMPOSER_BUSY") != "",
		caretHome:   os.Getenv("FAKECLI_COMPOSER_CARET_HOME") != "",
		pasteOnly:   os.Getenv("FAKECLI_COMPOSER_PASTE_ONLY") != "",
		draft:       os.Getenv("FAKECLI_COMPOSER_DRAFT"),
	}
}

func composeUntilStopped(stop <-chan os.Signal, c *composer) int {
	raw := exec.CommandContext(context.Background(), "stty", "raw", "-echo")
	raw.Stdin = os.Stdin
	if err := raw.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "fakecli: composer needs a terminal: %v\n", err)
		return 2
	}
	if err := c.start(); err != nil {
		return 2
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 4096)
		for {
			n, err := os.Stdin.Read(buf)
			if n > 0 && c.feed(buf[:n]) != nil {
				return
			}
			if err != nil {
				return
			}
		}
	}()
	select {
	case <-done:
		return 0
	case <-stop:
		return exitStopped
	}
}

func (c *composer) start() error {
	if _, err := io.WriteString(c.out, "\x1b[?2004h"); err != nil {
		return err
	}
	return c.paint()
}

func (c *composer) paint() error {
	if c.busy {
		return nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "\x1b[%d;1H\x1b[J%s%s", composerRow, c.prefix, strings.ReplaceAll(c.draft, "\n", "\r\n"))
	ghost := c.ghost != "" && c.draft == ""
	if ghost {
		fmt.Fprintf(&b, "\x1b[2m%s\x1b[22m", c.ghost)
	}
	if ghost || (c.caretHome && c.draft != "") {
		fmt.Fprintf(&b, "\x1b[%d;%dH", composerRow, uniseg.StringWidth(c.prefix)+1)
	}
	_, err := io.WriteString(c.out, b.String())
	return err
}

func (c *composer) feed(chunk []byte) error {
	c.unprocessed += string(chunk)
	for c.unprocessed != "" {
		var more bool
		var err error
		if c.inPaste {
			more, err = c.stepPaste()
		} else {
			more, err = c.stepTyped()
		}
		if err != nil || !more {
			return err
		}
	}
	return nil
}

func (c *composer) stepPaste() (bool, error) {
	if i := strings.Index(c.unprocessed, pasteEnd); i >= 0 {
		c.take(c.unprocessed[:i])
		c.unprocessed = c.unprocessed[i+len(pasteEnd):]
		c.inPaste = false
		return true, c.paint()
	}
	held := partialSuffix(c.unprocessed, pasteEnd)
	cut := len(c.unprocessed) - held
	c.take(c.unprocessed[:cut])
	c.unprocessed = c.unprocessed[cut:]
	return false, nil
}

func (c *composer) stepTyped() (bool, error) {
	switch {
	case strings.HasPrefix(c.unprocessed, pasteStart):
		c.unprocessed = c.unprocessed[len(pasteStart):]
		c.inPaste = true
		return true, nil
	case c.unprocessed == "\x1b":
		c.unprocessed = ""
		return false, appendLine(c.interrupted, c.draft)
	case strings.HasPrefix(pasteStart, c.unprocessed):
		return false, nil
	case c.unprocessed[0] == '\r':
		c.unprocessed = c.unprocessed[1:]
		return true, c.submit()
	}
	typed := c.unprocessed[:1]
	c.unprocessed = c.unprocessed[1:]
	if c.pasteOnly {
		return true, nil
	}
	c.take(typed)
	if c.busy {
		return true, nil
	}
	_, err := io.WriteString(c.out, typed)
	return true, err
}

func (c *composer) take(s string) {
	if !c.busy {
		c.draft += s
	}
}

func (c *composer) submit() error {
	if c.busy {
		return nil
	}
	if err := appendLine(c.submitted, c.draft); err != nil {
		return err
	}
	c.draft = ""
	return c.paint()
}

func appendLine(path, text string) error {
	line, err := json.Marshal(text)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Clean(path), os.O_APPEND|os.O_CREATE|os.O_WRONLY|syscall.O_CLOEXEC, 0o600)
	if err != nil {
		return err
	}
	_, werr := f.Write(append(line, '\n'))
	return errors.Join(werr, f.Close())
}

func partialSuffix(s, marker string) int {
	for n := min(len(marker)-1, len(s)); n > 0; n-- {
		if strings.HasSuffix(s, marker[:n]) {
			return n
		}
	}
	return 0
}
