package convert

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatimport"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

var ErrUnreadable = errors.New("records that cannot be read")

var ErrNotAtRest = errors.New("chatledger: the converted chat is not at rest")

const (
	ruleSession = iota
	ruleTurnStart
	ruleText
	ruleTool
	ruleSubagent
	ruleMarker
	ruleAsk
	rulePlan
	ruleTurnEnd
	rulePrompt
	ruleRunner
)

func Chat(
	in chat.Chat,
	owner chatimport.Owner,
) (
	chatimport.Result,
	error,
) {
	if len(in.Unreadable) > 0 && nothingRead(in) {
		return chatimport.Result{}, fmt.Errorf("chatledger: convert %s: %w: %s", in.ChatID, ErrUnreadable, chatimport.Clip(strings.Join(in.Unreadable, "; "), chatimport.NoteBytes))
	}
	c := &conversion{
		chatID: in.ChatID, skipped: slices.Concat(in.Unreadable, in.Partial), leftOut: len(in.Unreadable), partial: len(in.Partial),
	}
	c.bindSessions(in, owner)
	c.turns(in)
	c.subagents(in.Subagents)
	c.tools(in.Tools)
	c.interruptions(in.Interruptions)
	c.choices(in.Choices)
	c.prompts(in.Prompts)
	c.markLeftOut()
	c.runners(in.Runners)
	if c.err != nil {
		return chatimport.Result{}, fmt.Errorf("chatledger: convert %s: %w", in.ChatID, c.err)
	}
	rows, err := c.ordered()
	if err != nil {
		return chatimport.Result{}, err
	}
	return chatimport.Result{Rows: rows, Skipped: c.skipped, LeftOut: c.leftOut + c.partial}, nil
}

func nothingRead(in chat.Chat) bool {
	return len(in.Conversations)+len(in.Turns)+len(in.Tools)+len(in.Subagents)+len(in.Interruptions)+
		len(in.Choices)+len(in.Prompts)+len(in.Runners) == 0
}

const maxNamedRecords = 20

func leftOutNamed(skipped []string) []string {
	return slices.Clone(skipped[:min(len(skipped), maxNamedRecords)])
}

func (c *conversion) markLeftOut() {
	if c.leftOut+c.partial == 0 {
		return
	}
	what := inWords(c.leftOut) + " could not be converted"
	switch {
	case c.leftOut == 0 && c.partial == 1:
		what = "1 legacy record was converted only in part"
	case c.leftOut == 0:
		what = inWords(c.partial) + " were converted only in part"
	case c.partial > 0:
		what += fmt.Sprintf(", and %d more only in part", c.partial)
	}
	c.emit(ruleMarker, c.latest.Add(time.Microsecond), 0, ledgerrow.KindMarker, "", "", marker.Marker{Kind: marker.Unreadable, Detail: what, Records: leftOutNamed(c.skipped)})
}

func inWords(n int) string {
	if n == 1 {
		return "1 legacy record"
	}
	return fmt.Sprintf("%d legacy records", n)
}

func (c *conversion) emit(
	rule int,
	at time.Time,
	legacySeq int64,
	kind ledgerrow.Kind,
	turnID string,
	scope string,
	body any,
) {
	r, err := ledgerrow.NewRow(kind, turnID, scope, body)
	if err != nil {
		c.err = errors.Join(c.err, err)
		return
	}
	r.At = Micros(at)
	if r.At.After(c.latest) {
		c.latest = r.At
	}
	c.out = append(c.out, chatimport.Entry{Row: r, Rule: rule, LegacySeq: legacySeq, N: len(c.out)})
}

func (c *conversion) skipf(
	format string,
	args ...any,
) {
	c.skipped = append(c.skipped, chatimport.Clip(fmt.Sprintf(format, args...), chatimport.ReasonBytes))
	c.leftOut++
}

func (c *conversion) ordered() (
	rows []ledgerrow.Row,
	err error,
) {
	slices.SortStableFunc(c.out, func(
		a chatimport.Entry,
		b chatimport.Entry,
	) int {
		return cmp.Or(a.Row.At.Compare(b.Row.At), cmp.Compare(a.Rule, b.Rule),
			cmp.Compare(a.LegacySeq, b.LegacySeq), cmp.Compare(a.N, b.N))
	})
	rows = make([]ledgerrow.Row, 0, len(c.out))
	st := ledger.State{ChatID: c.chatID}
	for i, e := range c.out {
		r := e.Row
		r.ChatID, r.Seq = c.chatID, int64(i+1)
		if err := ledger.Check(r); err != nil {
			return nil, fmt.Errorf("chatledger: convert %s: row %d: %w", c.chatID, r.Seq, err)
		}
		st.Apply(r)
		rows = append(rows, r)
	}
	if err := AtRest(st, c.adopted); err != nil {
		return nil, fmt.Errorf("chatledger: convert %s: %w", c.chatID, err)
	}
	return rows, nil
}

func AtRest(
	st ledger.State,
	adopted map[string]struct{},
) error {
	if t, ok := st.RunningTurn(); ok {
		return fmt.Errorf("%w: turn %s runs", ErrNotAtRest, t.ID)
	}
	if p := st.PendingPrompts(); len(p) > 0 {
		return fmt.Errorf("%w: prompt %s is pending", ErrNotAtRest, p[0].RequestID)
	}
	if a := st.Subagents(); len(a) > 0 {
		return fmt.Errorf("%w: subagent %s is live", ErrNotAtRest, a[0].Scope)
	}
	if r, ok := st.LiveRunner(); ok && !held(adopted, r.RunnerID) {
		return fmt.Errorf("%w: runner %s is live", ErrNotAtRest, r.RunnerID)
	}
	return nil
}

func TurnID(
	chatID string,
	legacyID string,
) string {
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte("crowbar:layout1:"+chatID+":"+legacyID)).String()
}

func Micros(t time.Time) time.Time { return time.UnixMicro(t.UnixMicro()).UTC() }

func held(
	set map[string]struct{},
	id string,
) (
	found bool,
) {
	_, found = set[id]
	return found
}
