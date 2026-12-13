package thread

func New(
	ports Ports,
) Usecase {
	return Usecase{
		Creation:    &creationService{creator: ports.Creator, submitter: ports.Submitter},
		Retries:     &retryService{retrier: ports.Retrier},
		Reads:       &readService{registry: ports.Registry, snapshots: ports.Snapshots},
		Edits:       &editService{settings: ports.Settings},
		Surface:     &surfaceService{surfaces: ports.SurfaceSetter},
		Structure:   &structureService{mover: ports.Mover, canceller: ports.MoveCanceller, deleter: ports.Deleter},
		Prompts:     &promptService{prompter: ports.Prompter},
		Answers:     &answerService{answerer: ports.Answerer},
		Halts:       &haltService{stopper: ports.Stopper},
		Sessions:    &sessionService{resumer: ports.Resumer},
		Attachments: &attachmentService{storage: ports.Storage},
		Uploads:     &uploadService{chunker: ports.Chunker},
		Feeds:       &feedService{pages: ports.Pages},
		Artifacts:   &artifactService{evidence: ports.Evidence, surface: ports.Surface},
	}
}
