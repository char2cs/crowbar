package alarm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/courier"
	store "github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/alarm"
)

const (
	idSeparator     = "/"
	payloadKey      = "key"
	payloadDue      = "due-ms"
	beyondAll       = int64(math.MaxInt64)
	resolveFailure  = "extension: alarm %s of %s: %w"
	payloadFailure  = "extension: alarm payload of %s: %w"
	unreadAlarms    = "extension: alarms cannot be read"
	unsentAlarm     = "extension: alarm cannot be sent"
	unarmedAlarm    = "extension: alarm timer not armed"
	unresolvedAlarm = "extension: alarm cannot follow the zone"
)

type clockwork struct {
	ports   Ports
	changed chan struct{}
}

func (c *clockwork) Set(
	ctx context.Context,
	owner extension.ID,
	key string,
	spaceID string,
	when Moment,
) error {
	record := store.Record{
		ID:      owner.String() + idSeparator + key,
		Owner:   owner.String(),
		SpaceID: spaceID,
		Key:     key,
		AtMs:    int64(min(when.AtMs, uint64(beyondAll))),
		Local:   when.Local,
		Receipt: c.ports.Identifiers.New(),
	}
	if err := c.resolve(&record); err != nil {
		return err
	}
	if err := c.ports.Writer.Put(ctx, record); err != nil {
		return err
	}
	c.wake()
	return nil
}

func (c *clockwork) resolve(
	record *store.Record,
) error {
	if record.Local == "" {
		return nil
	}
	moment, err := c.ports.Zone.Resolve(record.Local)
	if err != nil {
		return fmt.Errorf(resolveFailure, record.Key, record.Owner, err)
	}
	record.AtMs = moment.UnixMilli()
	return nil
}

func (c *clockwork) Clear(
	ctx context.Context,
	owner extension.ID,
	key string,
) error {
	return c.drop(ctx, owner, func(record store.Record) bool { return record.Key == key })
}

func (c *clockwork) LocalNow() string {
	return c.ports.Zone.Wall(c.ports.Now())
}

func (c *clockwork) drop(
	ctx context.Context,
	owner extension.ID,
	matching func(store.Record) bool,
) error {
	records, err := c.ports.Reader.Of(ctx, owner)
	if err != nil {
		return err
	}
	return c.dropAll(ctx, records, matching)
}

func (c *clockwork) dropAll(
	ctx context.Context,
	records []store.Record,
	matching func(store.Record) bool,
) error {
	var failures []error
	for _, record := range records {
		if matching(record) {
			failures = append(failures, c.ports.Writer.Drop(ctx, record))
		}
	}
	return errors.Join(failures...)
}

func (c *clockwork) ForgetOwner(
	ctx context.Context,
	owner extension.ID,
) error {
	return c.drop(ctx, owner, func(store.Record) bool { return true })
}

func (c *clockwork) ForgetSpace(
	ctx context.Context,
	spaceID string,
) error {
	records, err := c.ports.Reader.All(ctx)
	if err != nil {
		return err
	}
	return c.dropAll(ctx, records, func(record store.Record) bool { return record.SpaceID == spaceID })
}

func (c *clockwork) Spaces(
	ctx context.Context,
	id extension.ID,
) (
	spaces []string,
	err error,
) {
	records, err := c.ports.Reader.Of(ctx, id)
	if err != nil {
		return nil, err
	}
	for _, record := range records {
		spaces = append(spaces, record.SpaceID)
	}
	slices.Sort(spaces)
	return slices.Compact(spaces), nil
}

func (c *clockwork) Undelivered(
	ctx context.Context,
	id extension.ID,
) (
	errands []courier.Errand,
	err error,
) {
	records, err := c.ports.Reader.Of(ctx, id)
	if err != nil {
		return nil, err
	}
	now := c.ports.Now().UnixMilli()
	for _, record := range records {
		if record.AtMs > now {
			continue
		}
		errand, err := c.errand(record)
		if err != nil {
			return errands, err
		}
		errands = append(errands, errand)
	}
	return errands, nil
}

func (c *clockwork) errand(
	record store.Record,
) (
	errand courier.Errand,
	err error,
) {
	payload, err := json.Marshal(map[string]any{payloadKey: record.Key, payloadDue: record.AtMs})
	if err != nil {
		return errand, fmt.Errorf(payloadFailure, record.Key, err)
	}
	return courier.Errand{
		Extension: extension.ID(record.Owner),
		Event:     event.AlarmDue.String(),
		SpaceID:   record.SpaceID,
		Payload:   string(payload),
		Receipt:   record.Receipt,
		From:      c,
	}, nil
}

func (c *clockwork) Delivered(
	ctx context.Context,
	errand courier.Errand,
) error {
	return c.drop(ctx, errand.Extension, func(record store.Record) bool { return record.Receipt == errand.Receipt })
}

func (c *clockwork) Run(
	ctx context.Context,
) {
	zoneChanged := c.ports.Zone.Changed()
	for {
		c.look(ctx)
		select {
		case <-ctx.Done():
			return
		case <-c.changed:
		case <-c.ports.Timer.Fired():
		case <-zoneChanged:
			c.follow(ctx)
		}
	}
}

func (c *clockwork) wake() {
	select {
	case c.changed <- struct{}{}:
	default:
	}
}

func (c *clockwork) look(
	ctx context.Context,
) {
	records, err := c.ports.Reader.All(ctx)
	if err != nil {
		c.ports.Logger.ErrorContext(ctx, unreadAlarms, "error", err)
		return
	}
	now := c.ports.Now().UnixMilli()
	next := beyondAll
	for _, record := range records {
		if record.AtMs <= now {
			c.send(ctx, record)
			continue
		}
		next = min(next, record.AtMs)
	}
	c.arm(ctx, next)
}

func (c *clockwork) send(
	ctx context.Context,
	record store.Record,
) {
	errand, err := c.errand(record)
	if err != nil {
		c.ports.Logger.ErrorContext(ctx, unsentAlarm, "error", err)
		return
	}
	c.ports.Sender.Send(errand)
}

func (c *clockwork) arm(
	ctx context.Context,
	next int64,
) {
	if next == beyondAll {
		return
	}
	if err := c.ports.Timer.Arm(time.UnixMilli(next)); err != nil {
		c.ports.Logger.ErrorContext(ctx, unarmedAlarm, "error", err)
	}
}

func (c *clockwork) follow(
	ctx context.Context,
) {
	records, err := c.ports.Reader.All(ctx)
	if err != nil {
		c.ports.Logger.ErrorContext(ctx, unreadAlarms, "error", err)
		return
	}
	for _, record := range records {
		c.move(ctx, record)
	}
}

func (c *clockwork) move(
	ctx context.Context,
	record store.Record,
) {
	moved := record
	err := c.resolve(&moved)
	if err == nil && moved.AtMs != record.AtMs {
		err = c.ports.Writer.Put(ctx, moved)
	}
	if err != nil {
		c.ports.Logger.ErrorContext(ctx, unresolvedAlarm, "error", err)
	}
}
