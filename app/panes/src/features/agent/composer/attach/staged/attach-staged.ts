import type { AttachSummary } from '@/features/agent/composer/attach/staged/attach-summary'
import { formatAttachmentSize } from '@/features/agent/composer/plate/attachments/attachment-size'
import { UPLOAD_STATUS, type Staged } from '@/features/agent/composer/attach/staged/staged'

export const LIMIT_MB = 25

function statusNote(item: Staged): string | undefined {
  if (item.status === UPLOAD_STATUS.done) return 'Uploaded'
  if (item.status === UPLOAD_STATUS.waiting) return 'Waiting for the computer'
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
  const sending = items.filter((item) => item.status === UPLOAD_STATUS.uploading).length
  const worth = items.filter((item) => item.status !== UPLOAD_STATUS.bad).length
  const uploading = sending > 0
  return {
    ready: worth > 0 && !uploading,
    attachLabel: worth === 0 ? 'Attach files' : `Attach ${worth} ${worth === 1 ? 'file' : 'files'}`,
    hint: uploading ? `Uploading ${done} of ${done + sending}…` : null,
  }
}

export function insertableMarkdown(items: Staged[]): string[] {
  return items.flatMap((item) =>
    item.status === UPLOAD_STATUS.done && item.markdown ? [item.markdown] : [],
  )
}
