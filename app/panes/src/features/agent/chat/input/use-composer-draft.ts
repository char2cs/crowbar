import { useCallback, useRef, useState, useSyncExternalStore, type RefObject } from 'react'
import {
  loadPromptStashes,
  promptStashesSnapshot,
  savePromptStashes,
  stashPrompt,
  subscribePromptStashes,
} from '@/features/agent/composer/draft/stash/prompt-stash-persistence'
import type { PromptStash } from '@/features/agent/composer/draft/stash/prompt-stash'
import type { ChatMarkdownEditorHandle } from '@/features/agent/composer/plate/editor/chat-markdown-editor-handle'
import type { ComposerShape } from '@/features/agent/composer/plate/shape/composer-shape'
import type { ShapeOrigin } from '@/features/agent/composer/plate/shape/shape-origin'
import { useSlashCatalog } from '@/features/agent/hooks/prompt-assist/use-slash-catalog'
import { promptStashRegistry } from '@/features/agent/stores/prompt/prompt-stash-registry'
import { useMention } from '@/features/agent/hooks/prompt-assist/use-mention'
import type { ThreadRef } from '@/features/agent/composer/plate/attachments/link/thread-ref'
import { takeUnsent } from '@/features/agent/stores/outbox/chat-outbox'

const MSG_STASH_FIRST = 'Clear the current draft before restoring a stashed one.'
const MSG_RESTORE_SAVE = 'Could not update saved prompt stashes. The current draft was not changed.'

function dropSavedStash(wsId: string, chatId: string, item: PromptStash): string | null {
  const remaining = loadPromptStashes(wsId, chatId).filter((candidate) => candidate.id !== item.id)
  return savePromptStashes(promptStashRegistry, wsId, chatId, remaining) ? null : MSG_RESTORE_SAVE
}

interface EditorAccess {
  editorRef: RefObject<ChatMarkdownEditorHandle | null>
  read: () => string
  load: (text: string) => void
  clear: () => void
  putBack: (text: string) => boolean
}

function useEditorAccess(): EditorAccess & {
  completeMention: (mention: string | ThreadRef) => void
  completeCommand: (text: string) => void
} {
  const editorRef = useRef<ChatMarkdownEditorHandle>(null)
  const read = useCallback(() => editorRef.current?.getMarkdown() ?? '', [])
  const load = useCallback((text: string) => editorRef.current?.setMarkdown(text), [])
  const clear = useCallback(() => editorRef.current?.clear(), [])
  const completeMention = useCallback(
    (mention: string | ThreadRef) => editorRef.current?.completeMention(mention),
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

function useEditInstead(wsId: string, chatId: string, { read, load, putBack }: EditorAccess) {
  return useCallback(
    (text: string) => {
      const typed = read()
      if (typed.trim() === '') return load(text)
      if (!stashPrompt(promptStashRegistry, wsId, chatId, typed)) return void putBack(text)
      load(text)
    },
    [wsId, chatId, read, load, putBack],
  )
}

function useStashFlow({ wsId, chatId, editor, resetHistory }: StashFlowDeps) {
  const stashes = usePromptStashes(wsId, chatId)
  const { setPickerOpen, setError, ...notice } = useStashNotice()
  const editInstead = useEditInstead(wsId, chatId, editor)

  const takeIn = (unsent: string | null) => {
    setPickerOpen(false)
    if (unsent !== null) editInstead(unsent)
    setError('')
    resetHistory()
  }

  const restoreStash = (item: PromptStash) => {
    const unsent = takeUnsent(chatId, item.id)
    if (unsent !== undefined) return takeIn(unsent)
    const busy = editor.read().trim() !== ''
    const failure = busy ? MSG_STASH_FIRST : dropSavedStash(wsId, chatId, item)
    if (busy) setPickerOpen(false)
    if (failure) return setError(failure)
    setPickerOpen(false)
    editor.load(item.markdown)
    setError('')
    resetHistory()
  }

  const openStashes = () => {
    if (stashes.length === 1) return restoreStash(stashes[0])
    setError('')
    setPickerOpen(true)
  }

  return { ...notice, setError, stashes, restoreStash, openStashes, editInstead }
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
  const mention = useMention(wsId, chatId)
  const editor = useEditorAccess()
  const { settle, ...stash } = useStashFlow({
    wsId,
    chatId,
    editor,
    resetHistory: history.reset,
  })

  const mentionThread = () => {
    mention.offerThreads()
    editor.editorRef.current?.insertTrigger('@')
  }

  const noteShape = (shape: ComposerShape, origin: ShapeOrigin) => {
    if (origin === 'edit') history.reset()
    settle()
    slash.noteQuery(shape.slashQuery)
    mention.noteQuery(shape.mentionQuery)
  }

  return { ...editor, slash, mention, mentionThread, noteShape, ...stash }
}
