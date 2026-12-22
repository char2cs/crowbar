package payload_test

import (
	"testing"
)

func TestMatch_SelectsOnAVariantField(t *testing.T) {
	if !payloadOf(doc()).Match(map[string][]string{"item.type": {"commandExecution"}}, identity) {
		t.Fatal("want a match on item.type")
	}
	if payloadOf(doc()).Match(map[string][]string{"item.type": {"fileChange"}}, identity) {
		t.Fatal("must not match a different variant")
	}
}

func TestMatch_MatchesAnyValueInTheSet(t *testing.T) {
	when := map[string][]string{"item.type": {"fileChange", "commandExecution"}}
	if !payloadOf(doc()).Match(when, identity) {
		t.Fatal("a when: value may name a set; commandExecution is in it")
	}
}

func TestMatch_EmptyWhenMatchesEverything(t *testing.T) {
	if !payloadOf(doc()).Match(nil, identity) {
		t.Fatal("no when: means unconditional")
	}
	if !payloadOf(doc()).Match(map[string][]string{}, identity) {
		t.Fatal("an empty when: means unconditional")
	}
}

func TestMatch_AllClausesMustHold(t *testing.T) {
	when := map[string][]string{"item.type": {"commandExecution"}, "session_id": {"other"}}
	if payloadOf(doc()).Match(when, identity) {
		t.Fatal("when: is a conjunction; one failing clause fails the match")
	}
}

func TestMatch_MissingDiscriminatorDoesNotMatch(t *testing.T) {
	if payloadOf(doc()).Match(map[string][]string{"absent.field": {"anything"}}, identity) {
		t.Fatal("a missing discriminator must not match")
	}
}

func identity(path string) string { return path }
