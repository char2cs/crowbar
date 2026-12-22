package migration

import (
	"crypto/sha256"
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
)

type corpusBuilder struct {
	spec    plan.Spec
	home    string
	world   corpusWorld
	rng     *rand.Rand
	serials map[string]int
	minutes int
}

func newCorpusBuilder(
	spec plan.Spec,
	home string,
) *corpusBuilder {
	return &corpusBuilder{
		spec: spec,
		home: home,
		world: corpusWorld{
			trees:  map[string]tree.Tree{},
			ledger: map[string][]ledgerrow.Row{},
			absent: map[string]bool{},
		},
		rng:     rand.New(rand.NewPCG(spec.Seed, rngStream)),
		serials: map[string]int{},
	}
}

func (b *corpusBuilder) id(kind string) string {
	b.serials[kind]++
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d/%s/%d", b.spec.Seed, kind, b.serials[kind])))
	return uuid.UUID(sum[:16]).String()
}

func (b *corpusBuilder) clock() time.Time {
	b.minutes++
	return corpusEpoch().Add(time.Duration(b.minutes) * time.Minute)
}

func corpusEpoch() time.Time {
	return time.Date(corpusEpochYear, time.January, 1, 0, 0, 0, 0, time.UTC)
}

func (b *corpusBuilder) pick(words []string) string {
	return words[b.rng.IntN(len(words))]
}

func (b *corpusBuilder) order(parent string) int {
	key := "order/" + parent
	b.serials[key]++
	return b.serials[key]
}

func (b *corpusBuilder) treeFor(key string) tree.Tree {
	t, ok := b.world.trees[key]
	if !ok {
		t = tree.Empty(key)
		b.world.trees[key] = t
	}
	return t
}

func (b *corpusBuilder) mkdir(path string) {
	b.world.dirs = append(b.world.dirs, path)
}

func (b *corpusBuilder) file(
	path string,
	data string,
) {
	b.world.files = append(b.world.files, corpusFile{path: path, data: []byte(data)})
}
