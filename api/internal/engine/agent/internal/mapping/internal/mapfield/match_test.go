package mapfield_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapfield"
)

func TestMatch_SelectsOnAVariantField(t *testing.T) {
	if !mapfield.Match(doc(), map[string][]string{"item.type": {"commandExecution"}}) {
		t.Fatal("want a match on item.type")
	}
	if mapfield.Match(doc(), map[string][]string{"item.type": {"fileChange"}}) {
		t.Fatal("must not match a different variant")
	}
}

func TestMatch_MatchesAnyValueInTheSet(t *testing.T) {
	when := map[string][]string{"item.type": {"fileChange", "commandExecution"}}
	if !mapfield.Match(doc(), when) {
		t.Fatal("a when: value may name a set; commandExecution is in it")
	}
}

func TestMatch_EmptyWhenMatchesEverything(t *testing.T) {
	if !mapfield.Match(doc(), nil) {
		t.Fatal("no when: means unconditional")
	}
	if !mapfield.Match(doc(), map[string][]string{}) {
		t.Fatal("an empty when: means unconditional")
	}
}

func TestMatch_AllClausesMustHold(t *testing.T) {
	when := map[string][]string{"item.type": {"commandExecution"}, "session_id": {"other"}}
	if mapfield.Match(doc(), when) {
		t.Fatal("when: is a conjunction; one failing clause fails the match")
	}
}

func TestMatch_MissingDiscriminatorDoesNotMatch(t *testing.T) {
	if mapfield.Match(doc(), map[string][]string{"absent.field": {"anything"}}) {
		t.Fatal("a missing discriminator must not match")
	}
}
