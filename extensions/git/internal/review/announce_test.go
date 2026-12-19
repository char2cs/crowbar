package review_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/event"
	domainfault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/change"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/discussion"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/fault"
)

func TestWaitsOfTheOwnerAreAnsweredByAnUnresolvedUserMessage(t *testing.T) {
	r := newRig(t)
	waits := r.openWaits(ownerOne, 2)
	other := r.openWaits(ownerTwo, 1)
	r.post(t, ownerOne, lineComment("hello"))
	completions := r.host.Calls.Completions()
	requireEqual(t, len(completions), 2)
	requireEqual(t, []string{completions[0].WaitID, completions[1].WaitID}, waits)
	requireEqual(t, completions[0].Result, completions[1].Result)
	requireEqual(t, r.host.Calls.List(ownerTwo), other)
	requireEqual(t, len(r.host.Calls.List(ownerOne)), 0)
}

type wakeCase struct {
	name     string
	setup    func(r *rig)
	act      func(r *rig) error
	wantWake bool
}

func (c wakeCase) run(t *testing.T) {
	r := newRig(t)
	posted := r.post(t, ownerOne, lineComment("root"))
	r.id = posted.ID
	c.setup(r)
	r.openWaits(ownerOne, 1)
	requireNoError(t, c.act(r))
	requireEqual(t, len(r.host.Calls.Completions()) == 1, c.wantWake)
}

func nothing(_ *rig) {}

func resolved(r *rig) {
	requireNoError(r.t, errOnly(r.service.Resolve(ownerOne, r.id)))
}

func agentAnswered(r *rig) {
	requireNoError(r.t, errOnly(r.service.Reply(ownerOne, r.id, agentComment("on it"))))
}

func userFollowedUp(r *rig) {
	agentAnswered(r)
	requireNoError(r.t, errOnly(r.service.Reply(ownerOne, r.id, userComment("more"))))
}

func TestWakeRules(t *testing.T) {
	cases := []wakeCase{
		{name: "an agent reply keeps waiting", setup: nothing, act: func(r *rig) error {
			return errOnly(r.service.Reply(ownerOne, r.id, agentComment("on it")))
		}},
		{name: "a user reply wakes", setup: agentAnswered, act: func(r *rig) error {
			return errOnly(r.service.Reply(ownerOne, r.id, userComment("more")))
		}, wantWake: true},
		{name: "resolving keeps waiting", setup: nothing, act: func(r *rig) error {
			return errOnly(r.service.Resolve(ownerOne, r.id))
		}},
		{name: "reopening with the user last wakes", setup: resolved, act: func(r *rig) error {
			return errOnly(r.service.Unresolve(ownerOne, r.id))
		}, wantWake: true},
		{name: "editing an unresolved user message wakes", setup: nothing, act: func(r *rig) error {
			return errOnly(r.service.EditMessage(ownerOne, r.id, "id-2", "edited"))
		}, wantWake: true},
		{name: "deleting the user reply leaves the agent last", setup: userFollowedUp, act: func(r *rig) error {
			return errOnly(r.service.DeleteMessage(ownerOne, r.id, "id-4"))
		}},
		{name: "deleting the only thread keeps waiting", setup: nothing, act: func(r *rig) error {
			return r.service.DeleteThread(ownerOne, r.id)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestAnAnswerIsDeliveredOnlyOnce(t *testing.T) {
	r := newRig(t)
	r.openWaits(ownerOne, 1)
	posted := r.post(t, ownerOne, lineComment("root"))
	requireNoError(t, errOnly(r.service.Reply(ownerOne, posted.ID, userComment("again"))))
	requireEqual(t, len(r.host.Calls.Completions()), 1)
}

func TestWakeFailuresAreAnnouncedAfterTheCommit(t *testing.T) {
	r := newRig(t)
	r.openWaits(ownerOne, 1)
	r.host.Faults.Inject(domainfault.CallCallsComplete, domainfault.NewError(domainfault.KindFailed, "boom"), 1)
	thread, err := r.service.Post(ownerOne, lineComment("hello"))
	requireKind[fault.AnnounceError](t, err)
	requireContains(t, err, "boom")
	listed, listErr := r.service.List(ownerOne)
	requireNoError(t, listErr)
	requireEqual(t, listed, []discussion.Thread{thread})
}

type announceCase struct {
	name string
	call func(r *rig) error
}

func (c announceCase) run(t *testing.T) {
	r := newRig(t)
	posted := r.post(t, ownerOne, lineComment("root"))
	r.host.Faults.Inject(domainfault.CallEventsEmit, domainfault.NewError(domainfault.KindFailed, "boom"), 1)
	r.id = posted.ID
	requireKind[fault.AnnounceError](t, c.call(r))
}

func TestEventFailuresAreAnnounced(t *testing.T) {
	cases := []announceCase{
		{name: "post", call: func(r *rig) error { return errOnly(r.service.Post(ownerOne, lineComment("x"))) }},
		{name: "reply", call: func(r *rig) error { return errOnly(r.service.Reply(ownerOne, r.id, userComment("x"))) }},
		{name: "delete thread", call: func(r *rig) error { return r.service.DeleteThread(ownerOne, r.id) }},
		{name: "mark viewed", call: func(r *rig) error { return errOnly(r.service.MarkViewed(ownerOne, nil)) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestAnUnreadableViewedRecordStillWakesAndSurfaces(t *testing.T) {
	r := newRig(t)
	_, err := r.host.Storage.Set("review/o1/viewed", []byte("{"), nil)
	requireNoError(t, err)
	r.openWaits(ownerOne, 1)
	err = errOnly(r.service.Post(ownerOne, lineComment("hello")))
	requireKind[fault.AnnounceError](t, err)
	requireContains(t, err, "decode review/o1/viewed")
	requireEqual(t, len(r.host.Calls.Completions()), 1)
	requireEqual(t, r.host.Events.Emitted(), []event.Event(nil))
}

func TestReviewChangedEventCarriesTheViewedMarks(t *testing.T) {
	r := newRig(t)
	_, err := r.service.MarkViewed(ownerOne, []change.ViewedMark{{Path: "a.go", Signature: "M||1|0"}})
	requireNoError(t, err)
	r.post(t, ownerOne, lineComment("hello"))
	want := event.Event{Name: "git.review-changed", Payload: `{"workspace":"o1","viewed":{"a.go":"M||1|0"}}`}
	requireEqual(t, r.host.Events.Emitted(), []event.Event{want, want})
}

func TestReviewChangedEventWithoutMarksCarriesAnEmptyObject(t *testing.T) {
	r := newRig(t)
	r.post(t, ownerOne, lineComment("hello"))
	want := event.Event{Name: "git.review-changed", Payload: `{"workspace":"o1","viewed":{}}`}
	requireEqual(t, r.host.Events.Emitted(), []event.Event{want})
}

const anaAvatar = "data:image/png;base64,AAA"

func avatarsOf(thread discussion.Thread) (urls []string) {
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
	_, err = r.service.Reply(ownerOne, posted.ID, discussion.Comment{Author: "bob", Body: "hi"})
	requireNoError(t, err)
	_, err = r.service.Reply(ownerOne, posted.ID, discussion.Comment{Body: "anonymous"})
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
