<<<<<<< HEAD:app/panes/src/features/agent/composer/lib/attach-staged.ts
import type { AttachSummary } from '@/features/agent/composer/attach/staged/attach-summary'
import { UPLOAD_STATUS, type Staged } from '@/features/agent/composer/attach/staged/staged'
import type { NativeAttachSheet } from '@/features/window/native-chrome/types/sheet/native-attach-sheet'
=======
import type { AttachSummary } from '@/features/agent/composer/attach/staged/attach-summary'
import { UPLOAD_STATUS, type Staged } from '@/features/agent/composer/attach/staged/staged'
import type { NativeAttachSheet } from '@/features/window/native-chrome/types/sheet/native-attach-sheet'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/attach/staged/attach-staged.ts

export const LIMIT_MB = 25

const BYTES_PER_KB = 1024
const BYTES_PER_MB = BYTES_PER_KB * BYTES_PER_KB

function sizeLabel(bytes: number | null): string {
  if (bytes === null) return ''
  if (bytes < BYTES_PER_MB) return `${Math.max(1, Math.round(bytes / BYTES_PER_KB))} KB`
  return `${(bytes / BYTES_PER_MB).toFixed(1).replace(/\.0$/, '')} MB`
}

function statusNote(item: Staged): string | undefined {
  if (item.status === UPLOAD_STATUS.done) return 'Uploaded'
  return item.status === UPLOAD_STATUS.uploading ? 'Uploading…' : item.problem
}

export function rowNote(item: Staged): string {
  const size = sizeLabel(item.bytes)
  const midUpload =
    item.status === UPLOAD_STATUS.uploading && item.bytes && item.loaded !== undefined
  if (midUpload) return `${sizeLabel(item.loaded ?? null)} of ${size} · Uploading…`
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
