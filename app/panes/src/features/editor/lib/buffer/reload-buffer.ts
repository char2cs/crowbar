import { readDocument } from '@/lib/api/document/documents'
import {
  documentRefOf,
  documentUri,
  isUntitledRef,
} from '@/features/editor/documents/registry/document-ref'
import { applyExternalText, documentText } from '@/features/editor/documents/model/document-text'
import { awaitsRetry, retryLoad } from '@/features/editor/documents/open/open-document'
import { cancelPendingWrites, findEditorBuffer } from './buffer-save'
import type { PathedBuffer } from './pathed-buffer'

const OUTCOME = { reloaded: 'reloaded', kept: 'kept', failed: 'failed' } as const

type ReloadOutcome = (typeof OUTCOME)[keyof typeof OUTCOME]

function isReloadable(buffer: PathedBuffer | null): buffer is PathedBuffer {
  return buffer !== null && !buffer.isVirtual && !isUntitledRef(buffer)
}

export async function reloadBufferFromDisk(
  bufferId: string,
  confirmDiscard: (buffer: PathedBuffer) => boolean,
): Promise<ReloadOutcome> {
  const opened = findEditorBuffer(bufferId)
  if (!isReloadable(opened)) return OUTCOME.failed
  if (awaitsRetry(opened)) return (await retryLoad(opened)) ? OUTCOME.reloaded : OUTCOME.failed
  const ref = documentRefOf(opened)
  const seen = documentText(ref)
  const buffer = findEditorBuffer(bufferId)
  if (seen === null || !buffer) return OUTCOME.failed
  if (buffer.isDirty && !confirmDiscard(buffer)) return OUTCOME.kept
  cancelPendingWrites(documentUri(ref))

  let disk: string
  try {
    disk = (await readDocument(ref)).text
  } catch {
    return OUTCOME.failed
  }

  if (documentText(ref) !== seen) return OUTCOME.kept
  applyExternalText(ref, disk, { saved: true })
  return OUTCOME.reloaded
}
