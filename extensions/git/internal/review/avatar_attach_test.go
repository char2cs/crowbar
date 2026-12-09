package review_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

const anaAvatar = "data:image/png;base64,AAA"

func avatarsOf(thread review.Thread) (urls []string) {
	for _, message := range thread.Messages {
		urls = append(urls, message.AvatarURL)
	}
	return urls
}

func TestAvatarsAreAttachedToPeopleOnly(t *testing.T) {
	r := newRig(t)
	r.avatars.urls["ana"] = anaAvatar
	r.avatars.failing["bob"] = true
	posted := r.post(t, ownerOne, lineComment("root"))
	requireEqual(t, avatarsOf(posted), []string{anaAvatar})
	_, err := r.service.Reply(ownerOne, posted.ID, agentComment("agent"))
	requireNoError(t, err)
	_, err = r.service.Reply(ownerOne, posted.ID, review.Comment{Author: "bob", Body: "hi"})
	requireNoError(t, err)
	_, err = r.service.Reply(ownerOne, posted.ID, review.Comment{Body: "anonymous"})
	requireNoError(t, err)
	r.avatars.requests = nil
	listed, err := r.service.List(ownerOne)
	requireNoError(t, err)
	requireEqual(t, avatarsOf(listed[0]), []string{anaAvatar, "", "", ""})
	requireEqual(t, r.avatars.requests, []string{"ana", "bob"})
}

func TestAvatarsAreNeverStored(t *testing.T) {
	r := newRig(t)
	r.avatars.urls["ana"] = anaAvatar
	posted := r.post(t, ownerOne, lineComment("root"))
	stored, found, err := r.host.Storage.Get("review/o1/" + posted.ID)
	requireNoError(t, err)
	requireEqual(t, found, true)
	requireEqual(t, strings.Contains(string(stored.Value), "avatarUrl"), false)
}
