import { create } from 'zustand'
import { report } from '@/lib/errors/report'
import { getDB } from '@/lib/persistence/idb/idb'
import { WriteQueue } from '@/lib/persistence/idb/write-queue'
import type { StoredDraftFile } from '@/lib/persistence/stored-draft-file'

interface DroppedPath {
  path: string
  name: string
  size?: number
}

export type DraftFile = File | DroppedPath

const STORE = 'draft-files'

const useShownFiles = create<Record<string, DraftFile[] | undefined>>()(() => ({}))
const queue = new WriteQueue()

export function useDraftFiles(draftId: string): DraftFile[] | undefined {
  return useShownFiles((shown) => shown[draftId])
}

function show(draftId: string, files: DraftFile[] | undefined): void {
  useShownFiles.setState({ [draftId]: files })
}

async function packed(file: DraftFile): Promise<StoredDraftFile> {
  if (!(file instanceof File)) return file
  const { name, type, lastModified } = file
  return { name, type, lastModified, bytes: await file.arrayBuffer() }
}

function unpacked(stored: StoredDraftFile): DraftFile {
  if ('path' in stored) return stored
  const { bytes, name, type, lastModified } = stored
  return new File([bytes], name, { type, lastModified })
}

async function kept(draftId: string): Promise<DraftFile[] | undefined> {
  const stored = await (await getDB()).get(STORE, draftId)
  return stored?.map(unpacked)
}

function inTurn(action: string, job: () => Promise<void>): Promise<void> {
  return queue.push(() => job().catch((err: unknown) => report(err, { action })))
}

export function openDraftFiles(draftId: string): Promise<void> {
  return inTurn('Could not read the attached files', async () => {
    show(draftId, await kept(draftId))
  })
}

export function changeDraftFiles(
  draftId: string,
  change: (held: DraftFile[]) => DraftFile[],
): Promise<void> {
  return inTurn('Could not attach that file', async () => {
    const next = change(useShownFiles.getState()[draftId] ?? (await kept(draftId)) ?? [])
    const stored = await Promise.all(next.map(packed))
    await (await getDB()).put(STORE, stored, draftId)
    show(draftId, next)
  })
}

export function forgetDraftFiles(draftId: string): Promise<void> {
  return inTurn('Could not put the sent files away', async () => {
    show(draftId, undefined)
    await (await getDB()).delete(STORE, draftId)
  })
}
