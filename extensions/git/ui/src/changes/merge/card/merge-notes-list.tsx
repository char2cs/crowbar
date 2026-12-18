import type { MergeNote } from '@/changes/merge/note/merge-note'

export function MergeNotesList({ notes }: { notes: MergeNote[] }) {
  return notes.map((note) => (
    <p key={`${note.tone}:${note.text}`} className={`ch-note ch-note-${note.tone}`}>
      {note.text}
    </p>
  ))
}
