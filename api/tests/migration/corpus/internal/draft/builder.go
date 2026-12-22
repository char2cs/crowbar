package draft

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/plan"

	"github.com/char2cs/crowbar/api/tests/migration/legacy/tree"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"

	"github.com/google/uuid"
)

const (
	corpusEpochYear = 2026
	rngStream       = 0x9e3779b97f4a7c15
	Permission      = "guarded"
)

type Builder struct {
	Spec    plan.Spec
	Home    string
	World   World
	rng     *rand.Rand
	serials map[string]int
	minutes int
}

func NewBuilder(
	spec plan.Spec,
	home string,
) *Builder {
	return &Builder{
		Spec: spec,
		Home: home,
		World: World{
			Trees:  map[string]tree.Tree{},
			Ledger: map[string][]ledgerrow.Row{},
			Absent: map[string]bool{},
		},
		rng:     rand.New(rand.NewPCG(spec.Seed, rngStream)),
		serials: map[string]int{},
	}
}

func (b *Builder) ID(kind string) string {
	b.serials[kind]++
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d/%s/%d", b.Spec.Seed, kind, b.serials[kind])))
	return uuid.UUID(sum[:16]).String()
}

func (b *Builder) Serial(kind string) int {
	return b.serials[kind]
}

func (b *Builder) Clock() time.Time {
	b.minutes++
	return Epoch().Add(time.Duration(b.minutes) * time.Minute)
}

func Epoch() time.Time {
	return time.Date(corpusEpochYear, time.January, 1, 0, 0, 0, 0, time.UTC)
}

func (b *Builder) Pick(words []string) string {
	return words[b.rng.IntN(len(words))]
}

func (b *Builder) Order(parent string) int {
	key := "order/" + parent
	b.serials[key]++
	return b.serials[key]
}

func (b *Builder) TreeFor(key string) tree.Tree {
	t, ok := b.World.Trees[key]
	if !ok {
		t = tree.Empty(key)
		b.World.Trees[key] = t
	}
	return t
}

func (b *Builder) Mkdir(path string) {
	b.World.Dirs = append(b.World.Dirs, path)
}

func (b *Builder) File(
	path string,
	data string,
) {
	b.World.Files = append(b.World.Files, File{Path: path, Data: []byte(data)})
}

func (b *Builder) Row(
	chatID string,
	kind ledgerrow.Kind,
	turnID string,
	body string,
) {
	rows := b.World.Ledger[chatID]
	b.World.Ledger[chatID] = append(rows, ledgerrow.Row{
		ChatID: chatID,
		Seq:    int64(len(rows) + 1),
		Kind:   kind,
		TurnID: turnID,
		At:     b.Clock(),
		Body:   json.RawMessage(body),
	})
}
