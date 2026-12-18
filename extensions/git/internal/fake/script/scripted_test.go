package script_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/process"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/script"
)

func TestScriptedConsumesStepsOncePerMatch(t *testing.T) {
	scripted := script.NewScripted(fault.NewFaults())
	scripted.Script(
		script.Step{Template: "git", Args: []string{"fetch"}, Stdout: "first"},
		script.Step{Template: "git", Args: []string{"fetch"}, Stdout: "second"},
	)
	fetch := process.Command{Template: "git", Args: []string{"fetch"}}
	var outputs []string
	for range 2 {
		child, err := scripted.Run(fetch)
		expect.NoError(t, err)
		stdout, _ := child.Output()
		outputs = append(outputs, string(stdout))
	}
	expect.Equal(t, outputs, []string{"first", "second"})
	expect.Equal(t, len(scripted.Unused()), 0)
	_, err := scripted.Run(fetch)
	expect.Kind(t, err, fault.KindInvalid)
}

func TestScriptedStepFailure(t *testing.T) {
	scripted := script.NewScripted(fault.NewFaults())
	timeout := fault.NewError(fault.KindTimeout, "fetch")
	scripted.Script(script.Step{Template: "git", Failure: &timeout})
	_, err := scripted.Run(process.Command{Template: "git"})
	expect.Kind(t, err, fault.KindTimeout)
}

func TestScriptedRecordsCommandsAndUnusedSteps(t *testing.T) {
	scripted := script.NewScripted(fault.NewFaults())
	scripted.Script(script.Step{Template: "gh", Args: []string{"pr", "list"}})
	command := process.Command{Template: "git", Args: []string{"status"}, Cwd: "/w"}
	_, err := scripted.Run(command)
	expect.Kind(t, err, fault.KindInvalid)
	expect.Equal(t, scripted.Commands(), []process.Command{command})
	expect.Equal(t, len(scripted.Unused()), 1)
}

func TestScriptedInjectedFault(t *testing.T) {
	faults := fault.NewFaults()
	scripted := script.NewScripted(faults)
	faults.Inject(fault.CallProcessRun, fault.NewError(fault.KindDeniedNeedsApproval, "process:git"), 1)
	_, err := scripted.Run(process.Command{Template: "git"})
	expect.Kind(t, err, fault.KindDeniedNeedsApproval)
	expect.Equal(t, len(scripted.Commands()), 0)
}
