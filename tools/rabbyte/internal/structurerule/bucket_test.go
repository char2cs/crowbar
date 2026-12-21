package structurerule_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/structurerule"
)

func TestJudgeBucketNames(t *testing.T) {
	for _, name := range []string{
		"role", "roles", "impl", "util", "utils", "helper", "helpers",
		"common", "misc", "base", "generic", "stuff", "sub", "other",
	} {
		t.Run(name, func(t *testing.T) {
			assertMessages(t, structurerule.Judge(".", []string{"api/" + name}), "bucket")
		})
	}
}
