package rig

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func ReparentRule() fake.Constraint {
	then := "git.reparent"
	return fake.Constraint{On: "move", Effect: "run", Then: &then}
}

func DenyRule() fake.Constraint {
	return fake.Constraint{On: "file-write", Effect: "deny", Reason: "Read-only: this branch is locked"}
}

func LockBadge() []fake.Decoration {
	icon := "lock-fill"
	return []fake.Decoration{{Badge: &fake.Badge{Icon: &icon, Lead: true}}}
}
