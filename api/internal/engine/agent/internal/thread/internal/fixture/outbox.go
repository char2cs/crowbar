package fixture

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"sync"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

const insertFact = "INSERT INTO fake_outbox (id, name, target) VALUES (?, ?, ?)"

type Outbox struct {
	mu     sync.Mutex
	facts  []event.Fact
	FailOn event.Name
}

func (o *Outbox) Emit(
	ctx context.Context,
	tx any,
	fact event.Fact,
) error {
	conn, ok := tx.(*sql.Tx)
	if !ok {
		return errors.New("outbox: not the writer's transaction")
	}
	if _, err := conn.ExecContext(ctx, insertFact, fact.ID, fact.Name, fact.Target); err != nil {
		return err
	}
	if fact.Name == o.FailOn {
		return assert.AnError
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	o.facts = append(o.facts, fact)
	return nil
}

func (o *Outbox) Names() (
	names []event.Name,
) {
	o.mu.Lock()
	defer o.mu.Unlock()
	names = make([]event.Name, 0, len(o.facts))
	for _, fact := range o.facts {
		names = append(names, fact.Name)
	}
	return names
}

func (o *Outbox) Facts() []event.Fact {
	o.mu.Lock()
	defer o.mu.Unlock()
	return slices.Clone(o.facts)
}
