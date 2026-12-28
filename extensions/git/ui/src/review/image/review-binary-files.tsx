import { FileArchive, Image as ImageIcon } from '@phosphor-icons/react'
import { useState } from 'react'
import type { DiffScope } from '@/listing/diff-scope'
import type { ListedFile } from '@/listing/listed-file'
import { isImagePath } from './image-path'
import { ImagePreview } from './image-preview'

const MUTED = 'rv-muted'

const SHOWN_AT_ONCE = 100

interface ReviewBinaryFilesProps {
  files: readonly ListedFile[]
  scope: DiffScope
}

function BinaryRowLabel({ path }: ListedFile) {
  const image = isImagePath(path)
  return (
    <>
      {image ? <ImageIcon className={MUTED} /> : <FileArchive className={MUTED} />}
      <span className="rv-truncate rv-mono">{path}</span>
      <span className={MUTED}>{image ? 'Image' : 'Binary file'}</span>
    </>
  )
}

function ReviewBinaryFile({ file, scope }: { file: ListedFile; scope: DiffScope }) {
  const [open, setOpen] = useState(false)
  if (!isImagePath(file.path)) {
    return (
      <div className="rv-binary-file">
        <div className="rv-binary-row">
          <BinaryRowLabel {...file} />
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
        <BinaryRowLabel {...file} />
      </button>
      {open && (
        <div className="rv-binary-preview">
          <ImagePreview file={file} scope={scope} />
        </div>
      )}
    </div>
  )
}

export function ReviewBinaryFiles({ files, scope }: ReviewBinaryFilesProps) {
  const [shown, setShown] = useState(SHOWN_AT_ONCE)
  const hidden = files.length - shown
  return (
    <section aria-label="Binary files" className="rv-binary-files">
      {files.slice(0, shown).map((file) => (
        <ReviewBinaryFile key={file.path} file={file} scope={scope} />
      ))}
      {hidden > 0 && (
        <button
          type="button"
          className="rv-binary-row rv-link-button"
          onClick={() => setShown((current) => current + SHOWN_AT_ONCE)}
        >
          Show more ({hidden})
        </button>
      )}
    </section>
  )
}
