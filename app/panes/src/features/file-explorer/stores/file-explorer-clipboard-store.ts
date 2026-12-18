import { create } from 'zustand'
import { copyFileNode, renameFileNode } from '@/features/files/lib/file-tree-api'
import { getBaseName, joinPath } from '@/lib/file/file-paths'
import { createSelectors } from '@/lib/store/zustand-selectors'
import { UserFacingError } from '@/lib/errors/user-facing-error'
import type { ClipboardEntry } from './clipboard-entry'

const COPY = 'copy'
const CUT = 'cut'

interface FileClipboardState {
  entries: ClipboardEntry[]
  operation: typeof COPY | typeof CUT
  wsId: string | null
}

interface PastedEntry {
  source_path: string
  destination_path: string
  is_dir: boolean
  success: boolean
}

interface FileClipboardStore {
  clipboard: FileClipboardState | null
  actions: {
    copy: (entries: ClipboardEntry[], wsId: string | null) => Promise<void>
    cut: (entries: ClipboardEntry[], wsId: string | null) => Promise<void>
    paste: (targetDirectory: string, wsId: string | null) => Promise<PastedEntry[]>
    clear: () => Promise<void>
  }
}

interface PasteRequest {
  clipboard: FileClipboardState
  targetDirectory: string
  wsId: string
}

function transfer(
  request: PasteRequest,
  entry: ClipboardEntry,
  destination: string,
): Promise<void> {
  const { clipboard, wsId } = request
  return clipboard.operation === CUT
    ? renameFileNode(wsId, entry.path, destination)
    : copyFileNode(wsId, entry.path, destination)
}

async function pasteEntry(request: PasteRequest, entry: ClipboardEntry): Promise<PastedEntry> {
  const name = getBaseName(entry.path)
  const destination = request.targetDirectory ? joinPath(request.targetDirectory, name) : name
  const outcome = { source_path: entry.path, destination_path: destination, is_dir: entry.is_dir }
  try {
    await transfer(request, entry, destination)
    return { ...outcome, success: true }
  } catch {
    return { ...outcome, success: false }
  }
}

async function pasteEntries(
  request: PasteRequest,
  entries: ClipboardEntry[],
  done: PastedEntry[],
): Promise<PastedEntry[]> {
  const [entry, ...rest] = entries
  if (!entry) return done
  const pasted = await pasteEntry(request, entry)
  return pasteEntries(request, rest, [...done, pasted])
}

function pasteSequentially(request: PasteRequest): Promise<PastedEntry[]> {
  return pasteEntries(request, request.clipboard.entries, [])
}

function remainingAfterCut(clipboard: FileClipboardState, results: PastedEntry[]) {
  const failed = new Set(results.flatMap((result) => (result.success ? [] : [result.source_path])))
  const remaining = clipboard.entries.filter((entry) => failed.has(entry.path))
  return remaining.length > 0 ? { ...clipboard, entries: remaining } : null
}

function requirePasteRequest(
  clipboard: FileClipboardState,
  targetDirectory: string,
  wsId: string | null,
): PasteRequest {
  if (!wsId) throw new Error('no workspace to paste into')
  if (clipboard.wsId !== wsId) {
    throw new UserFacingError('Copied from another workspace — paste there, or copy again here')
  }
  return { clipboard, targetDirectory, wsId }
}

type SetClipboard = (state: Pick<FileClipboardStore, 'clipboard'>) => void
type GetClipboard = () => FileClipboardStore

async function pasteFromClipboard(
  set: SetClipboard,
  get: GetClipboard,
  targetDirectory: string,
  wsId: string | null,
): Promise<PastedEntry[]> {
  const clipboard = get().clipboard
  if (!clipboard || clipboard.entries.length === 0) return []

  const request = requirePasteRequest(clipboard, targetDirectory, wsId)
  const results = await pasteSequentially(request)
  if (clipboard.operation === CUT) set({ clipboard: remainingAfterCut(clipboard, results) })
  return results
}

function createClipboardActions(
  set: SetClipboard,
  get: GetClipboard,
): FileClipboardStore['actions'] {
  return {
    copy: async (entries, wsId) => set({ clipboard: { entries, operation: COPY, wsId } }),
    cut: async (entries, wsId) => set({ clipboard: { entries, operation: CUT, wsId } }),
    paste: (targetDirectory, wsId) => pasteFromClipboard(set, get, targetDirectory, wsId),
    clear: async () => set({ clipboard: null }),
  }
}

const useFileClipboardStoreBase = create<FileClipboardStore>()((set, get) => ({
  clipboard: null,
  actions: createClipboardActions(set, get),
}))

export const useFileClipboardStore = createSelectors(useFileClipboardStoreBase)
