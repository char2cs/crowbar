import { create } from 'zustand'
import { ATTACHMENT_LIMIT } from '@/features/agent/api/upload/upload-chat-attachment'
import type { UploadChatAttachmentInput } from '@/features/agent/api/upload/upload-chat-attachment-input'
import { report } from '@/lib/errors/report'
import { UserFacingError } from '@/lib/errors/user-facing-error'
import { commit, getDB } from '@/lib/persistence/idb/idb'
import { WriteQueue } from '@/lib/persistence/idb/write-queue'
import type { StoredDraftFile } from '@/lib/persistence/stored-draft-file'
import { fileNameOf, readDesktopFile } from '@/lib/shell/desktop-file-upload'
import { isPhone } from '@/lib/shell/platform'

export type DraftFile = File | Extract<StoredDraftFile, { path: string }>

const STORE = 'draft-files'
const NOT_ATTACHED = 'Could not attach that file'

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

async function owned(file: DraftFile): Promise<DraftFile> {
  if (file instanceof File || !isPhone()) return file
  return readDesktopFile(file, ATTACHMENT_LIMIT).catch((cause: unknown) => {
    throw new UserFacingError(`${file.name} can no longer be read. Attach it again.`, { cause })
  })
}

async function allOwned(files: DraftFile[]): Promise<DraftFile[]> {
  const read = await Promise.allSettled(files.map(owned))
  return read.flatMap((outcome) => {
    if (outcome.status === 'fulfilled') return [outcome.value]
    report(outcome.reason, { action: NOT_ATTACHED })
    return []
  })
}

async function keep(draftId: string, files: DraftFile[]): Promise<void> {
  const next = await allOwned(files)
  const stored = await Promise.all(next.map(packed))
  await (await getDB()).put(STORE, stored, draftId)
  show(draftId, next)
}

export async function storedDraftFiles(draftId: string): Promise<DraftFile[] | undefined> {
  const stored = await (await getDB()).get(STORE, draftId)
  return stored?.map(unpacked)
}

function inTurn(action: string, job: () => Promise<void>): Promise<void> {
  return queue.push(() => job().catch((err: unknown) => report(err, { action })))
}

export function openDraftFiles(draftId: string): Promise<void> {
  return inTurn('Could not read the attached files', async () => {
    const held = await storedDraftFiles(draftId)
    const hasPicked = isPhone() && held?.some((file) => !(file instanceof File))
    if (held && hasPicked) return keep(draftId, held)
    show(draftId, held)
  })
}

export function changeDraftFiles(
  draftId: string,
  change: (held: DraftFile[]) => DraftFile[],
): Promise<void> {
  return inTurn(NOT_ATTACHED, async () => {
    const held = useShownFiles.getState()[draftId] ?? (await storedDraftFiles(draftId))
    await keep(draftId, change(held ?? []))
  })
}

export function forgetDraftFiles(draftId: string): Promise<void> {
  return inTurn('Could not put the sent files away', async () => {
    show(draftId, undefined)
    await (await getDB()).delete(STORE, draftId)
  })
}

export function draftFileOf(input: UploadChatAttachmentInput): DraftFile {
  if ('file' in input) return input.file
  const { path, name = fileNameOf(path), size } = input
  return { path, name, size }
}

const pathOf = (file: DraftFile) => (file instanceof File ? undefined : file.path)

function isSameFile(one: DraftFile, other: DraftFile): boolean {
  const named = one.name === other.name && one.size === other.size
  return named && pathOf(one) === pathOf(other)
}

function without(held: DraftFile[], gone: DraftFile[]): DraftFile[] {
  return gone.reduce((left, file) => {
    const at = left.findIndex((candidate) => isSameFile(candidate, file))
    return at === -1 ? left : [...left.slice(0, at), ...left.slice(at + 1)]
  }, held)
}

export function dropDraftFiles(draftId: string, gone: DraftFile[]): Promise<void> {
  return inTurn('Could not put the sent files away', async () => {
    const held = useShownFiles.getState()[draftId] ?? (await storedDraftFiles(draftId))
    const left = without(held ?? [], gone)
    if (left.length > 0) return keep(draftId, left)
    show(draftId, undefined)
    await (await getDB()).delete(STORE, draftId)
  })
}

async function moveStored(draftId: string, chatId: string): Promise<void> {
  const tx = (await getDB()).transaction(STORE, 'readwrite')
  await commit(tx, async () => {
    const stored = await tx.store.get(draftId)
    if (stored) await tx.store.put(stored, chatId)
    await tx.store.delete(draftId)
  })
}

export function moveDraftFiles(draftId: string, chatId: string): Promise<void> {
  return inTurn('Could not hand the attached files on', async () => {
    show(draftId, undefined)
    await moveStored(draftId, chatId)
    show(chatId, await storedDraftFiles(chatId))
  })
}

const sendingOf = (chatId: string) => `crowbar:draft-files:${chatId}`

export async function whileSendingFiles(chatId: string, send: () => Promise<void>): Promise<void> {
  await navigator.locks.request(sendingOf(chatId), send)
}

async function forgetUnlessSending(id: string): Promise<void> {
  await navigator.locks.request(sendingOf(id), { ifAvailable: true }, (free) =>
    free ? forgetDraftFiles(id) : undefined,
  )
}

export async function forgetDraftFilesUnless(isThere: (id: string) => boolean): Promise<void> {
  const ids = await (await getDB()).getAllKeys(STORE)
  const gone = ids.filter((id) => !isThere(id))
  await Promise.all(gone.map(forgetUnlessSending))
}
