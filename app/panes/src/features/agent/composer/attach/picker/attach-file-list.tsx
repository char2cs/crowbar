import { XIcon } from '@phosphor-icons/react'
import { percentOf, rowNote } from '@/features/agent/composer/attach/staged/attach-staged'
import type { Staged } from '@/features/agent/composer/attach/staged/staged'

const REMOVE_ICON_SIZE = 13

function UploadBar({ item }: { item: Staged }) {
  if (item.status !== 'uploading') return null
  const percent = percentOf(item) ?? undefined
  return (
    <div
      className="attach-bar"
      role="progressbar"
      aria-label={`Uploading ${item.name}`}
      aria-valuenow={percent}
      data-determinate={percent === undefined ? undefined : ''}
    >
      <i style={percent === undefined ? undefined : { width: `${percent}%` }} />
    </div>
  )
}

function RetryButton({ retry }: { retry: (() => void) | undefined }) {
  if (!retry) return null
  return (
    <button type="button" className="attach-retry" onClick={retry}>
      Retry
    </button>
  )
}

function AttachFileRow({ item, onRemove }: { item: Staged; onRemove: (id: number) => void }) {
  return (
    <div className="attach-file" data-status={item.status}>
      <div className="attach-file-text">
        <div className="attach-file-name">{item.name}</div>
        <div className="attach-file-note">
          {rowNote(item)}
          <RetryButton retry={item.retry} />
        </div>
        <UploadBar item={item} />
      </div>
      <button
        type="button"
        className="attach-x"
        aria-label={`Remove ${item.name}`}
        onClick={() => onRemove(item.id)}
      >
        <XIcon size={REMOVE_ICON_SIZE} />
      </button>
    </div>
  )
}

export function AttachFileList({
  items,
  onRemove,
}: {
  items: Staged[]
  onRemove: (id: number) => void
}) {
  if (items.length === 0) return null
  return (
    <div className="attach-files" data-testid="attach-file-list">
      {items.map((item) => (
        <AttachFileRow key={item.id} item={item} onRemove={onRemove} />
      ))}
    </div>
  )
}
