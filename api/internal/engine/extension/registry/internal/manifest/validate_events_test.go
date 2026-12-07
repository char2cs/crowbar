package manifest_test

import (
	"testing"
)

func TestValidateEvents(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "empty subscription", old: "subscribe: [space.opened,", replacement: `subscribe: ["", space.opened,`, key: "events.subscribe"},
		{name: "repeated subscription", old: "subscribe: [space.opened,", replacement: "subscribe: [space.opened, space.opened,", key: "events.subscribe"},
		{name: "empty watch ignore", old: `watch-ignore: [".git/objects/**",`, replacement: `watch-ignore: ["",`, key: "events.watch-ignore"},
		{name: "emit of another extension", old: "emit:      [git.review-changed]", replacement: "emit:      [other.review-changed]", key: "events.emit"},
		{name: "emit without name", old: "emit:      [git.review-changed]", replacement: "emit:      [git.]", key: "events.emit"},
		{name: "emit without schema", old: "emit:      [git.review-changed]", replacement: "emit:      [git.review-opened]", key: "events.emit"},
		{name: "emit repeated", old: "emit:      [git.review-changed]", replacement: "emit:      [git.review-changed, git.review-changed]", key: "events.emit"},
	})
}
