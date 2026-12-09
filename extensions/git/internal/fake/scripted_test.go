package fake_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func TestScriptedConsumesStepsOncePerMatch(t *testing.T) {
	scripted := fake.NewScripted(fake.NewFaults())
	scripted.Script(
		fake.Step{Template: "git", Args: []string{"fetch"}, Stdout: "first"},
		fake.Step{Template: "git", Args: []string{"fetch"}, Stdout: "second"},
	)
	fetch := fake.Command{Template: "git", Args: []string{"fetch"}}
	var outputs []string
	for range 2 {
		child, err := scripted.Run(fetch)
		requireNoError(t, err)
		stdout, _ := child.Output()
		outputs = append(outputs, string(stdout))
	}
	requireEqual(t, outputs, []string{"first", "second"})
	requireEqual(t, len(scripted.Unused()), 0)
	_, err := scripted.Run(fetch)
	requireKind(t, err, fake.KindInvalid)
}

func TestScriptedStepFailure(t *testing.T) {
	scripted := fake.NewScripted(fake.NewFaults())
	timeout := fake.NewError(fake.KindTimeout, "fetch")
	scripted.Script(fake.Step{Template: "git", Failure: &timeout})
	_, err := scripted.Run(fake.Command{Template: "git"})
	requireKind(t, err, fake.KindTimeout)
}

func TestScriptedRecordsCommandsAndUnusedSteps(t *testing.T) {
	scripted := fake.NewScripted(fake.NewFaults())
	scripted.Script(fake.Step{Template: "gh", Args: []string{"pr", "list"}})
	command := fake.Command{Template: "git", Args: []string{"status"}, Cwd: "/w"}
	_, err := scripted.Run(command)
	requireKind(t, err, fake.KindInvalid)
	requireEqual(t, scripted.Commands(), []fake.Command{command})
	requireEqual(t, len(scripted.Unused()), 1)
}

func TestScriptedInjectedFault(t *testing.T) {
	faults := fake.NewFaults()
	scripted := fake.NewScripted(faults)
	faults.Inject(fake.CallProcessRun, fake.NewError(fake.KindDeniedNeedsApproval, "process:git"), 1)
	_, err := scripted.Run(fake.Command{Template: "git"})
	requireKind(t, err, fake.KindDeniedNeedsApproval)
	requireEqual(t, len(scripted.Commands()), 0)
}
