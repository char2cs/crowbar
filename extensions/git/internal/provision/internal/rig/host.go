package rig

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	domainfolder "github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	domainoperation "github.com/char2cs/crowbar/extensions/git/internal/fake/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/intake"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/style"
)

type hostFolders struct {
	Host   *fake.Host
	Pinned map[string]string
}

func (f *hostFolders) AllocatePath(
	space string,
	hint string,
) (
	path string,
	err error,
) {
	if pinned, found := f.Pinned[hint]; found {
		return pinned, nil
	}
	path, err = f.Host.Folders.AllocatePath(space, hint)
	f.Pinned[hint] = path
	return path, err
}

func (f *hostFolders) Upsert(
	space string,
	spec spec.Spec,
) error {
	_, err := f.Host.Folders.Upsert(toFake(space, spec), nil)
	return err
}

func (f *hostFolders) List(space string) (
	specs []spec.Spec,
	err error,
) {
	listed, err := f.Host.Folders.List(space)
	for _, folder := range listed {
		specs = append(specs, fromFake(folder.Spec))
	}
	return specs, err
}

func toFake(
	space string,
	spec spec.Spec,
) domainfolder.FolderSpec {
	return domainfolder.FolderSpec{
		SpaceID: space,
		Key:     spec.Key,
		Parent:  spec.Parent,
		Path:    spec.Path,
		Style: domainfolder.Style{
			Icon:      spec.Style.Icon,
			Font:      string(spec.Style.Font),
			Label:     spec.Style.Label,
			Subtext:   spec.Style.Subtext,
			TitleFrom: string(spec.Style.TitleFrom),
			View:      spec.Style.View,
		},
		State:     domainfolder.FolderState{Phase: string(spec.State.Phase), Detail: spec.State.Detail},
		ForThread: spec.ForThread,
	}
}

func fromFake(specValue domainfolder.FolderSpec) spec.Spec {
	return spec.Spec{
		Key:    specValue.Key,
		Parent: specValue.Parent,
		Path:   specValue.Path,
		Style: style.Style{
			Icon:      specValue.Style.Icon,
			Font:      style.Font(specValue.Style.Font),
			Label:     specValue.Style.Label,
			Subtext:   specValue.Style.Subtext,
			TitleFrom: style.TitleFrom(specValue.Style.TitleFrom),
			View:      specValue.Style.View,
		},
		State:     spec.State{Phase: spec.Phase(specValue.State.Phase), Detail: specValue.State.Detail},
		ForThread: specValue.ForThread,
	}
}

type hostOperation struct {
	operation *domainoperation.Operation
}

func (o hostOperation) SaveState(state string) {
	o.operation.SaveState(state)
}

func (o hostOperation) Succeed() error {
	return o.operation.Finish(domainoperation.Outcome{Succeeded: true})
}

func (o hostOperation) Fail(reason string) error {
	return o.operation.Finish(domainoperation.Outcome{Text: reason})
}

type hostOperations struct {
	Host *fake.Host
}

func (o hostOperations) Start(
	kind string,
	label string,
	folder *string,
	thread *string,
) (
	operation port.Operation,
	err error,
) {
	started, err := o.Host.Operations.Start(kind, label, folder, thread)
	if err != nil {
		return nil, err
	}
	return hostOperation{operation: started}, nil
}

type recordingImporter struct {
	Requests []intake.ImportRequest
	Key      string
}

func (i *recordingImporter) Import(
	_ invocation.Call,
	request intake.ImportRequest,
) (
	key string,
	err error,
) {
	i.Requests = append(i.Requests, request)
	return i.Key, nil
}

type sequenceNames struct {
	Queue []string
}

func (n *sequenceNames) Short() string {
	next := n.Queue[0]
	n.Queue = n.Queue[1:]
	return next
}

type recorder struct {
	Messages []string
}

func (r *recorder) Warn(message string) {
	r.Messages = append(r.Messages, message)
}
