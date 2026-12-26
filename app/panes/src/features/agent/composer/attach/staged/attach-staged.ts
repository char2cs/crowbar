import type { AttachSummary } from '@/features/agent/composer/attach/staged/attach-summary'
import { formatAttachmentSize } from '@/features/agent/composer/plate/attachments/attachment-size'
import { UPLOAD_STATUS, type Staged } from '@/features/agent/composer/attach/staged/staged'
import type { NativeAttachSheet } from '@/features/window/native-chrome/sheet/native-attach-sheet'

export const LIMIT_MB = 25

function statusNote(item: Staged): string | undefined {
  if (item.status === UPLOAD_STATUS.done) return 'Uploaded'
  return item.status === UPLOAD_STATUS.uploading ? 'Uploading…' : item.problem
}

export function rowNote(item: Staged): string {
  const size = formatAttachmentSize(item.bytes)
  const midUpload =
    item.status === UPLOAD_STATUS.uploading && item.bytes && item.loaded !== undefined
  if (midUpload) return `${formatAttachmentSize(item.loaded ?? null)} of ${size} · Uploading…`
  return [size, statusNote(item)].filter(Boolean).join(' · ')
}

export function percentOf(item: Staged): number | null {
  return item.bytes && item.loaded !== undefined
    ? Math.round((item.loaded / item.bytes) * 100)
    : null
}

export function summarize(items: Staged[]): AttachSummary {
  const done = items.filter((item) => item.status === UPLOAD_STATUS.done).length
  const worth = items.filter((item) => item.status !== UPLOAD_STATUS.bad).length
  const uploading = worth > done
  return {
    ready: done > 0 && !uploading,
    attachLabel: worth === 0 ? 'Attach files' : `Attach ${worth} ${worth === 1 ? 'file' : 'files'}`,
    hint: uploading ? `Uploading ${done} of ${worth}…` : null,
  }
}

export function attachSheetFiles(items: Staged[]): NativeAttachSheet['files'] {
  return items.map((item) => ({
    id: String(item.id),
    name: item.name,
    detail: rowNote(item),
    status: item.status,
    percent: item.status === UPLOAD_STATUS.uploading ? percentOf(item) : null,
    canRetry: item.retry !== undefined,
  }))
}
