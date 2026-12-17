import { useCallback, useRef, useState, useSyncExternalStore } from 'react'
import {
  addPromptStash,
  createPromptStash,
  loadPromptStashes,
  promptStashesSnapshot,
  savePromptStashes,
  subscribePromptStashes,
  type PromptStash,
} from '@/features/agent/composer/lib/prompt-stash-persistence'
import type {
  ChatMarkdownEditorHandle,
  ComposerShape,
} from '@/features/agent/composer/plate/chat-markdown-editor'
import { useSlashCatalog } from '@/features/agent/hooks/use-slash-catalog'
import { useFileMention } from '@/features/agent/hooks/use-file-mention'

interface DraftDeps {
  wsId: string
  chatId: string
  providerId: string
  catalogActive: boolean
  history: { reset: () => void }
}

type ShapeNote = (shape: ComposerShape, edited: boolean) => void

interface StashContext {
  wsId: string
  chatId: string
  read: () => string
  load: (text: string) => void
  clear: () => void
  setError: (message: string) => void
  setStashPickerOpen: (open: boolean) => void
  slash: { reset: () => void }
  history: { reset: () => void }
}

const STASH_BLOCKED = 'Stash or clear the current draft before restoring another one.'
const RESTORE_FAILED = 'Could not update saved prompt stashes. The current draft was not changed.'
const STASH_TOO_LARGE = 'This draft is too large to stash.'
const STASH_FAILED = 'Could not save this prompt stash. The current draft was not changed.'

function restoreStash(ctx: StashContext, item: PromptStash) {
  if (ctx.read().trim()) {
    ctx.setStashPickerOpen(false)
    ctx.setError(STASH_BLOCKED)
    return
  }
  const remaining = loadPromptStashes(ctx.wsId, ctx.chatId).filter(
    (candidate) => candidate.id !== item.id,
  )
  if (!savePromptStashes(ctx.wsId, ctx.chatId, remaining)) {
    ctx.setError(RESTORE_FAILED)
    return
  }
  ctx.setStashPickerOpen(false)
  ctx.load(item.markdown)
  ctx.setError('')
  ctx.history.reset()
}

function stashDraft(ctx: StashContext, markdown: string) {
  const item = createPromptStash(markdown)
  if (!item) {
    ctx.setError(STASH_TOO_LARGE)
    return
  }
  const next = addPromptStash(loadPromptStashes(ctx.wsId, ctx.chatId), item)
  if (!savePromptStashes(ctx.wsId, ctx.chatId, next)) {
    ctx.setError(STASH_FAILED)
    return
  }
  ctx.setStashPickerOpen(false)
  ctx.clear()
  ctx.setError('')
  ctx.slash.reset()
  ctx.history.reset()
}

function openStashes(ctx: StashContext, stashes: PromptStash[]) {
  if (stashes.length === 0) return
  if (stashes.length === 1) {
    restoreStash(ctx, stashes[0])
    return
  }
  ctx.setError('')
  ctx.setStashPickerOpen(true)
}

function useStashes(wsId: string, chatId: string): PromptStash[] {
  return useSyncExternalStore(subscribePromptStashes, () => promptStashesSnapshot(wsId, chatId))
}

function useEditorBridge() {
  const editorRef = useRef<ChatMarkdownEditorHandle>(null)
  const read = useCallback(() => editorRef.current?.getMarkdown() ?? '', [])
  const load = useCallback((text: string) => editorRef.current?.setMarkdown(text), [])
  const clear = useCallback(() => editorRef.current?.clear(), [])
  const completeMention = useCallback(
    (text: string) => editorRef.current?.completeMention(text),
    [],
  )
  const completeCommand = useCallback(
    (text: string) => editorRef.current?.completeCommand(text),
    [],
  )
  const putBack = useCallback((text: string) => {
    if (!editorRef.current) return false
    editorRef.current.appendMarkdown(text)
    return true
  }, [])
  return { editorRef, read, load, clear, completeMention, completeCommand, putBack }
}

export function useComposerDraft({ wsId, chatId, providerId, catalogActive, history }: DraftDeps) {
  const editor = useEditorBridge()
  const slash = useSlashCatalog({ wsId, chatId, providerId, active: catalogActive })
  const mention = useFileMention(wsId)
  const stashes = useStashes(wsId, chatId)
  const [stashPickerOpen, setStashPickerOpen] = useState(false)
  const [error, setError] = useState('')
  const { read, load, clear } = editor
  const stash = { wsId, chatId, read, load, clear, setError, setStashPickerOpen, slash, history }

  const noteShape: ShapeNote = (shape, edited) => {
    if (edited) history.reset()
    if (error) setError('')
    if (stashPickerOpen) setStashPickerOpen(false)
    slash.noteQuery(shape.slashQuery)
    mention.noteQuery(shape.mentionQuery)
  }

  const stashOrRestore = (markdown: string) => {
    if (markdown.trim()) return stashDraft(stash, markdown)
    openStashes(stash, stashes)
  }

  return {
    ...editor,
    slash,
    mention,
    noteShape,
    stashes,
    stashPickerOpen,
    closeStashPicker: () => setStashPickerOpen(false),
    restoreStash: (item: PromptStash) => restoreStash(stash, item),
    stashOrRestore,
    error,
    setError,
  }
}
