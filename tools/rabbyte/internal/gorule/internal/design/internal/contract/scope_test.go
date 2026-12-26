package contract_test

import "testing"

func TestScopeResolvesLocalEmbedsAcrossFiles(t *testing.T) {
	counts := countsOf(t, map[string]string{
		"a.go": "package p\n\ntype A interface {\n\tB\n\tOne()\n}\n",
		"b.go": "package p\n\ntype B interface {\n\tTwo()\n\tThree()\n}\n",
	})
	assertCounts(t, counts, map[string]int{"A": 3, "B": 2})
}

func TestScopeIgnoresImportsOutsideTheModule(t *testing.T) {
	counts := countsOf(t, map[string]string{
		"a.go": "package p\n\nimport \"fmt\"\n\ntype A interface {\n\tfmt.Stringer\n\tOne()\n}\n",
	})
	assertCounts(t, counts, map[string]int{"A": 1})
}
