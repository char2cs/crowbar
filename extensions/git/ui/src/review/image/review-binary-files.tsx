import { FileArchive, Image as ImageIcon } from '@phosphor-icons/react'
import { useState } from 'react'
import type { ReviewFileEntry } from '@/review/file/review-file-entry'
import type { DiffScope } from '@/review/file/diff-scope'
import { ImagePreview } from './image-preview'

const MUTED = 'rv-muted'

interface ReviewBinaryFilesProps {
  entries: readonly ReviewFileEntry[]
  scope: DiffScope
}

function BinaryRowLabel({ entry }: { entry: ReviewFileEntry }) {
  const image = entry.kind === 'image'
  return (
    <>
      {image ? <ImageIcon className={MUTED} /> : <FileArchive className={MUTED} />}
      <span className="rv-truncate rv-mono">{entry.path}</span>
      <span className={MUTED}>{image ? 'Image' : 'Binary file'}</span>
    </>
  )
}

function ReviewBinaryFile({ entry, scope }: { entry: ReviewFileEntry; scope: DiffScope }) {
  const [open, setOpen] = useState(false)
  if (entry.kind !== 'image') {
    return (
      <div className="rv-binary-file">
        <div className="rv-binary-row">
          <BinaryRowLabel entry={entry} />
        </div>
      </div>
    )
  }
  return (
    <div className="rv-binary-file">
      <button
        type="button"
        aria-expanded={open}
        className="rv-binary-row rv-binary-toggle"
        onClick={() => setOpen((current) => !current)}
      >
        <BinaryRowLabel entry={entry} />
      </button>
      {open && (
        <div className="rv-binary-preview">
          <ImagePreview file={entry.file} fileName={entry.path} scope={scope} />
        </div>
      )}
    </div>
  )
}

export function ReviewBinaryFiles({ entries, scope }: ReviewBinaryFilesProps) {
  return (
    <section aria-label="Binary files" className="rv-binary-files">
      {entries.map((entry) => (
        <ReviewBinaryFile key={entry.path} entry={entry} scope={scope} />
      ))}
    </section>
  )
}
