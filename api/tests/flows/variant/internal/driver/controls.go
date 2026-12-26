package driver

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/variant/observe"
)

type Controls struct {
	*Log
	PaneText   string
	PaneValue  string
	Elements   []observe.Element
	Late       int
	Queued     [][]observe.Element
	Restarted  bool
	Relaunched []observe.Element
}

func (c *Controls) Key(
	_ context.Context,
	chord string,
) error {
	return c.Record("key:" + chord)
}

func (c *Controls) Click(
	_ context.Context,
	target string,
	button string,
	count int,
) error {
	return c.Record("click:" + target + ":" + button + ":" + strconv.Itoa(count))
}

func (c *Controls) Drag(
	_ context.Context,
	from string,
	to string,
) error {
	return c.Record("drag:" + from + ":" + to)
}

func (c *Controls) SetText(
	_ context.Context,
	text string,
) error {
	return c.Record("clipboard-text:" + text)
}

func (c *Controls) SetImage(
	_ context.Context,
	path string,
) error {
	return c.Record("clipboard-image:" + path)
}

func (c *Controls) Activate(
	_ context.Context,
	path []string,
) error {
	return c.Record("menu:" + strings.Join(path, ">"))
}

func (c *Controls) Type(
	_ context.Context,
	text string,
) error {
	return c.Record("type:" + text)
}

func (c *Controls) Query(
	_ context.Context,
	label string,
) (
	string,
	error,
) {
	return c.PaneText, c.Record("query:" + label)
}

func (c *Controls) Snapshot(
	context.Context,
) (
	elements []observe.Element,
	err error,
) {
	err = c.Record("snapshot")
	c.Mu.Lock()
	defer c.Mu.Unlock()
	if c.Late > 0 {
		c.Late--
		return nil, err
	}
	if len(c.Queued) > 0 {
		elements, c.Queued = c.Queued[0], c.Queued[1:]
		return elements, err
	}
	if c.Restarted && c.Relaunched != nil {
		return c.Relaunched, err
	}
	return c.Elements, err
}

func (c *Controls) Eval(
	_ context.Context,
	label string,
	script string,
) (
	string,
	error,
) {
	return c.PaneValue, c.Record("eval:" + label + ":" + script)
}

func (c *Controls) Advance(
	_ context.Context,
	by time.Duration,
) error {
	return c.Record("advance:" + by.String())
}

func (c *Controls) Settled(
	context.Context,
) error {
	return c.Record("settled")
}

func (c *Controls) Restart(
	context.Context,
) error {
	c.Mu.Lock()
	c.Restarted = true
	c.Mu.Unlock()
	return c.Record("restart")
}
