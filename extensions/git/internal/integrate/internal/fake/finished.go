package fake

func RequireFinished(
	t Reporter,
	w *World,
	note string,
) {
	if w.Operation.Failed {
		t.Fatalf("operation failed: %+v", w.Operation)
	}
	if !w.Operation.Succeeded {
		t.Fatalf("operation did not succeed: %+v", w.Operation)
	}
	if w.Operation.Note != note {
		t.Fatalf("note = %q, want %q", w.Operation.Note, note)
	}
}
