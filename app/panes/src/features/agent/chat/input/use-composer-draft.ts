import { useCallback, useRef, useState, useSyncExternalStore, type RefObject } from 'react'
import {
  addPromptStash,
  createPromptStash,
  loadPromptStashes,
  promptStashesSnapshot,
  savePromptStashes,
  subscribePromptStashes,
} from '@/features/agent/composer/draft/stash/prompt-stash-persistence'
import type { PromptStash } from '@/features/agent/composer/draft/stash/prompt-stash'
import type { ChatMarkdownEditorHandle } from '@/features/agent/composer/plate/editor/chat-markdown-editor-handle'
import type { ComposerShape } from '@/features/agent/composer/plate/shape/composer-shape'
import type { ShapeOrigin } from '@/features/agent/composer/plate/shape/shape-origin'
import { useSlashCatalog } from '@/features/agent/hooks/prompt-assist/use-slash-catalog'
import { promptStashRegistry } from '@/features/agent/stores/prompt/prompt-stash-registry'
import { useFileMention } from '@/features/agent/hooks/prompt-assist/use-file-mention'

const MSG_STASH_FIRST = 'Stash or clear the current draft before restoring another one.'
const MSG_RESTORE_SAVE = 'Could not update saved prompt stashes. The current draft was not changed.'
const MSG_TOO_LARGE = 'This draft is too large to stash.'
const MSG_STASH_SAVE = 'Could not save this prompt stash. The current draft was not changed.'

function dropSavedStash(wsId: string, chatId: string, item: PromptStash): string | null {
  const remaining = loadPromptStashes(wsId, chatId).filter((candidate) => candidate.id !== item.id)
  return savePromptStashes(promptStashRegistry, wsId, chatId, remaining) ? null : MSG_RESTORE_SAVE
}

function saveDraftAsStash(wsId: string, chatId: string, markdown: string): string | null {
  const item = createPromptStash(markdown)
  if (!item) return MSG_TOO_LARGE
  const next = addPromptStash(loadPromptStashes(wsId, chatId), item)
  return savePromptStashes(promptStashRegistry, wsId, chatId, next) ? null : MSG_STASH_SAVE
}

interface EditorAccess {
  editorRef: RefObject<ChatMarkdownEditorHandle | null>
  read: () => string
  load: (text: string) => void
  clear: () => void
}

function useEditorAccess(): EditorAccess & {
  completeMention: (text: string) => void
  completeCommand: (text: string) => void
  putBack: (text: string) => boolean
} {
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
    editorRef.current?.appendMarkdown(text)
    return editorRef.current !== null
  }, [])
  return { editorRef, read, load, clear, completeMention, completeCommand, putBack }
}

interface StashFlowDeps {
  wsId: string
  chatId: string
  editor: EditorAccess
  resetSlash: () => void
  resetHistory: () => void
}

function useStashNotice() {
  const [stashPickerOpen, setPickerOpen] = useState(false)
  const [error, setError] = useState('')
  const settle = () => {
    if (error) setError('')
    if (stashPickerOpen) setPickerOpen(false)
  }
  const closeStashPicker = () => setPickerOpen(false)
  return { stashPickerOpen, setPickerOpen, closeStashPicker, error, setError, settle }
}

function usePromptStashes(wsId: string, chatId: string): PromptStash[] {
  return useSyncExternalStore(
    (listener) => subscribePromptStashes(promptStashRegistry, listener),
    () => promptStashesSnapshot(promptStashRegistry, wsId, chatId),
  )
}

function useStashFlow({ wsId, chatId, editor, resetSlash, resetHistory }: StashFlowDeps) {
  const stashes = usePromptStashes(wsId, chatId)
  const { setPickerOpen, setError, ...notice } = useStashNotice()

  const restoreStash = (item: PromptStash) => {
    const busy = editor.read().trim() !== ''
    const failure = busy ? MSG_STASH_FIRST : dropSavedStash(wsId, chatId, item)
    if (busy) setPickerOpen(false)
    if (failure) return setError(failure)
    setPickerOpen(false)
    editor.load(item.markdown)
    setError('')
    resetHistory()
  }

  const stashDraft = (markdown: string) => {
    const failure = saveDraftAsStash(wsId, chatId, markdown)
    if (failure) return setError(failure)
    setPickerOpen(false)
    setError('')
    editor.clear()
    resetSlash()
    resetHistory()
  }

  const stashOrRestore = (markdown: string) => {
    if (markdown.trim()) return stashDraft(markdown)
    if (stashes.length === 1) return restoreStash(stashes[0])
    if (stashes.length === 0) return
    setError('')
    setPickerOpen(true)
  }

  return { ...notice, setError, stashes, restoreStash, stashOrRestore }
}

interface DraftDeps {
  wsId: string
  chatId: string
  providerId: string
  catalogActive: boolean
  history: { reset: () => void }
}

export function useComposerDraft({ wsId, chatId, providerId, catalogActive, history }: DraftDeps) {
  const slash = useSlashCatalog({ wsId, chatId, providerId, active: catalogActive })
  const mention = useFileMention(wsId)
  const editor = useEditorAccess()
  const { settle, ...stash } = useStashFlow({
    wsId,
    chatId,
    editor,
    resetSlash: slash.reset,
    resetHistory: history.reset,
  })

  const noteShape = (shape: ComposerShape, origin: ShapeOrigin) => {
    if (origin === 'edit') history.reset()
    settle()
    slash.noteQuery(shape.slashQuery)
    mention.noteQuery(shape.mentionQuery)
  }

  return { ...editor, slash, mention, noteShape, ...stash }
}
