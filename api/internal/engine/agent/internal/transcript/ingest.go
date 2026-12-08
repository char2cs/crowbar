package transcript

type Ingest struct {
	deps    IngestDeps
	drafts  *RowDrafts
	manual  *ingestManual
	unbound *held
}

func NewIngest(
	deps IngestDeps,
) *Ingest {
	return &Ingest{
		deps:    deps,
		drafts:  NewRowDrafts(),
		manual:  &ingestManual{chats: map[string]bool{}},
		unbound: newHeld(),
	}
}

func (r *Ingest) ForgetChat(
	chatID string,
) {
	r.drafts.ForgetChat(chatID)
	r.manual.consume(chatID)
	r.unbound.release(chatID)
}

func (r *Ingest) ArmManualCompaction(
	chatID string,
) {
	r.manual.arm(chatID)
}
