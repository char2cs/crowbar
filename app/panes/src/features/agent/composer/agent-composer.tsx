import type { DragEvent, KeyboardEvent, ReactNode, Ref, RefObject } from 'react'
import { useCallback, useEffect, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import type { AgentTerminalWait } from '@/features/agent/api/agent-chat-reads'
import { useAnswerTerminalWait } from '@/features/agent/hooks/use-answer-terminal-wait'
import { AttachFileModal } from '@/features/agent/composer/attach-file-modal'
import { ComposerChoiceCarousel } from '@/features/agent/composer/composer-choice-carousel'
import { ComposerField } from '@/features/agent/composer/composer-field'
import { CompactionRain } from '@/features/agent/composer/compaction-rain'
import { ComposerHandle } from '@/features/agent/composer/composer-handle'
import { ComposerSignpost } from '@/features/agent/composer/composer-signpost'
import { ExcalidrawTakeover } from '@/features/agent/composer/excalidraw-takeover'
import { loadExcalidrawDesign } from '@/features/agent/composer/lib/excalidraw-design-persistence'
import {
  parseExcalidrawScene,
  type ParsedExcalidrawScene,
} from '@/features/agent/composer/plate/attachments/excalidraw-scene'
import type {
  CaretEdges,
  ChatMarkdownEditorHandle,
  ComposerShape,
} from '@/features/agent/composer/plate/chat-markdown-editor'
import { ComposerPlusButton } from '@/features/agent/composer/composer-plus-button'
import {
  acceptsTyping,
  resolveComposerState,
  type ComposerState,
} from '@/features/agent/composer/lib/composer-state'
import {
  AgentEmptyDocument,
  type AgentEmptyDocumentHandle,
} from '@/features/agent/chat/agent-empty-document'
import { isAttachShortcut } from '@/features/agent/composer/lib/plus-menu'
import { isMultiline } from '@/features/agent/composer/lib/handle-geometry'
import { IS_MOBILE } from '@/utils/platform'
import { useAttachmentUpload } from '@/features/agent/composer/lib/use-attachment-upload'
import { useTauriFileDrop } from '@/features/file-system/lib/tauri-file-drop'
import { report } from '@/lib/errors/report'
import { UserFacingError } from '@/lib/errors/user-facing-error'
import type { AskItem } from '@/features/agent/stores/lib/transcript-items'
import {
  clearExcalidrawEditRequest,
  useExcalidrawEditRequests,
} from '@/features/agent/composer/lib/excalidraw-edit-requests'
import { cn } from '@/lib/utils'

interface AgentComposerProps {
  wsId: string
  chatId: string
  asks: AskItem[]
  providerLabel: string
  live: boolean
  offline?: boolean
  working: boolean
  compacting: boolean
  sending: boolean
  locked?: boolean
  submitUnavailable: boolean
  terminalWait?: AgentTerminalWait
  feedError?: string
  canStop: boolean

  placement: 'document' | 'dock'
  focused: boolean
  greeting: string
  editorRef: RefObject<ChatMarkdownEditorHandle | null>
  slashOpen: boolean
  onShapeChange: (shape: ComposerShape, edited: boolean) => void
  onKeyDown: (
    event: KeyboardEvent<HTMLDivElement>,
    readMarkdown: () => string,
    caret: CaretEdges,
    shape: ComposerShape,
  ) => void
  onSend: () => void
  onStop: () => void
  onOpenTerminal: () => void
  controls?: ReactNode
  banner?: ReactNode
  headerClearancePx?: number
  documentRef?: Ref<AgentEmptyDocumentHandle>
  takeoverContainer?: HTMLElement | null
}

const LOCKED_DROP = 'This message is still being sent. Drop the file again in a moment.'

function refuseLockedDrop() {
  report(new UserFacingError(LOCKED_DROP), { action: 'Could not attach that file' })
}

export function AgentComposer(props: AgentComposerProps) {
  const [modal, setModal] = useState<'excalidraw' | 'attach-file' | null>(null)
  const [excalidrawInitialScene, setExcalidrawInitialScene] = useState<
    ParsedExcalidrawScene | undefined
  >(undefined)
  const { editorRef, focused, locked = false } = props
  const [focusedAtMount] = useState(focused)
  const pillRef = useRef<HTMLDivElement>(null)
  const docRef = useRef<HTMLDivElement>(null)
  const [dropTarget, setDropTarget] = useState(false)
  const [fieldHeight, setFieldHeight] = useState(20)
  const [empty, setEmpty] = useState(true)
  const { onShapeChange } = props
  const handleShape = useCallback(
    (shape: ComposerShape, edited: boolean) => {
      setEmpty(shape.empty)
      onShapeChange(shape, edited)
    },
    [onShapeChange],
  )

  const insertAttachmentMarkdown = useCallback(
    (md: string) => editorRef.current?.insertAttachmentMarkdown(md),
    [editorRef],
  )
  const insertPendingImage = useCallback(
    (objectUrl: string, alt: string) => editorRef.current?.insertPendingImage(objectUrl, alt),
    [editorRef],
  )
  const settlePendingImage = useCallback(
    (objectUrl: string, finalMarkdown: string | null) =>
      editorRef.current?.settlePendingImage(objectUrl, finalMarkdown),
    [editorRef],
  )

  const pendingExcalidrawEdit = useExcalidrawEditRequests((s) => s.requests[props.chatId])
  useEffect(() => {
    if (!pendingExcalidrawEdit) return
    setExcalidrawInitialScene(pendingExcalidrawEdit)
    // react-doctor-disable-next-line no-adjust-state-on-prop-change -- accepted: not a derived copy of pendingExcalidrawEdit, an external-store event handler. Both setState calls run in the same batched effect invocation, so the modal never paints with a stale/absent scene; clearExcalidrawEditRequest is itself a side effect that can't happen during render.
    setModal('excalidraw')
    clearExcalidrawEditRequest(props.chatId)
  }, [pendingExcalidrawEdit, props.chatId])

  const { uploadAndInsert } = useAttachmentUpload(
    props.wsId,
    props.chatId,
    insertAttachmentMarkdown,
    insertPendingImage,
    settlePendingImage,
  )

  const handleTauriDrop = useCallback(
    (paths: string[]) => {
      setDropTarget(false)
      if (locked) return refuseLockedDrop()
      for (const path of paths) void uploadAndInsert({ path })
    },
    [locked, uploadAndInsert],
  )

  useTauriFileDrop(pillRef, handleTauriDrop)

  const handlePillDragOver = useCallback(
    (e: DragEvent) => {
      if (!e.dataTransfer.types.includes('Files')) return
      e.preventDefault()
      setDropTarget(!locked)
    },
    [locked],
  )

  const handlePillDragLeave = useCallback((e: DragEvent) => {
    const related = e.relatedTarget as HTMLElement | null
    if (!related || !e.currentTarget.contains(related)) setDropTarget(false)
  }, [])

  const handlePillDrop = useCallback(
    (e: DragEvent) => {
      setDropTarget(false)
      if (!e.dataTransfer.types.includes('Files')) return
      e.preventDefault()
      if (locked) return refuseLockedDrop()
      for (const file of Array.from(e.dataTransfer.files)) void uploadAndInsert({ file })
    },
    [locked, uploadAndInsert],
  )

  const attachFiles = (files: File[]) => {
    for (const file of files) void uploadAndInsert({ file })
  }

  const handlePillKeyDown = (e: KeyboardEvent) => {
    if (!isAttachShortcut(e)) return
    e.preventDefault()
    setModal('attach-file')
  }

  const openExcalidraw = () => {
    const saved = loadExcalidrawDesign(props.wsId, props.chatId)
    setExcalidrawInitialScene((saved ? parseExcalidrawScene(saved) : null) ?? undefined)
    setModal('excalidraw')
  }

  const state = resolveComposerState({
    live: props.live,
    offline: props.offline,
    submitUnavailable: props.submitUnavailable,
    terminalWait: props.terminalWait,
    compacting: props.compacting,
    asks: props.asks,
    feedError: props.feedError,
  })
  const document = props.placement === 'document'
  const input = document || acceptsTyping(state)

  const focusedLate = focused && !focusedAtMount
  useEffect(() => {
    const untouched = !IS_MOBILE && !navigator.userActivation?.hasBeenActive
    if (focusedLate && untouched) editorRef.current?.focus()
  }, [focusedLate, editorRef])

  const wasInput = useRef(input)
  useEffect(() => {
    const returned = input && !wasInput.current
    wasInput.current = input
    const active = window.document.activeElement
    const free = !active || active === window.document.body
    const reclaims = returned && focused
    if (reclaims && free) editorRef.current?.focus()
  }, [input, focused, editorRef])

  const placeholder = document
    ? props.greeting
    : props.working || props.sending
      ? 'Queue a follow-up…'
      : IS_MOBILE
        ? 'Ask for a change…'
        : 'Ask for a change, or type / for commands'

  const plusButton = (
    <ComposerPlusButton
      onOpenExcalidraw={openExcalidraw}
      onOpenAttachFile={() => setModal('attach-file')}
      onFiles={attachFiles}
      onMentionFile={() => editorRef.current?.insertTrigger('@')}
      onStartCommand={() => editorRef.current?.startCommand()}
    />
  )

  const takeover = modal === 'excalidraw' && (
    <ExcalidrawTakeover
      wsId={props.wsId}
      chatId={props.chatId}
      open
      onClose={() => setModal(null)}
      onInsertMarkdown={insertAttachmentMarkdown}
      initialScene={excalidrawInitialScene}
    />
  )

  return (
    <>
      {!input && (
        <ComposerOccupant
          state={state}
          wsId={props.wsId}
          chatId={props.chatId}
          providerLabel={props.providerLabel}
          terminalWait={props.terminalWait}
          onOpenTerminal={props.onOpenTerminal}
          onStop={(props.working || props.sending) && props.canStop ? props.onStop : undefined}
        />
      )}
      <div
        ref={pillRef}
        hidden={!input}
        data-testid={document ? 'agent-empty-document' : undefined}
        className={cn(
          document ? 'docwrap' : 'pill',
          !document && isMultiline(fieldHeight) && 'multi',
          dropTarget && 'drop-target',
        )}
        data-touch={IS_MOBILE || undefined}
        onKeyDown={handlePillKeyDown}
        onDragOver={handlePillDragOver}
        onDragLeave={handlePillDragLeave}
        onDrop={handlePillDrop}
      >
        <div className="contents" inert={locked}>
          {!document && props.compacting && <CompactionRain width={IS_MOBILE ? 330 : 720} />}
          <div ref={docRef} className={document ? 'doc' : undefined}>
            <ComposerField
              ref={editorRef}
              wsId={props.wsId}
              chatId={props.chatId}
              placement={props.placement}
              autoFocus={focusedAtMount}
              placeholder={placeholder}
              locked={locked}
              expanded={props.slashOpen}
              controls={props.slashOpen ? 'agent-skill-picker' : undefined}
              onShapeChange={handleShape}
              onKeyDown={props.onKeyDown}
              onHeightChange={setFieldHeight}
            />
          </div>
          {document ? (
            <AgentEmptyDocument
              ref={props.documentRef}
              docRef={docRef}
              hasText={!empty}
              controls={props.controls}
              attach={plusButton}
              working={props.working}
              canStop={props.canStop}
              sending={props.sending}
              locked={locked}
              onSubmit={props.onSend}
              onStop={props.onStop}
              headerClearancePx={props.headerClearancePx}
              banner={props.banner}
            />
          ) : (
            <ComposerHandle
              fieldHeight={fieldHeight}
              hasText={!empty && !locked}
              working={props.working}
              canStop={props.canStop}
              sending={props.sending || locked}
              onSend={props.onSend}
              onStop={props.onStop}
              attach={plusButton}
            />
          )}
        </div>
      </div>
      {modal === 'attach-file' && (
        <AttachFileModal
          wsId={props.wsId}
          chatId={props.chatId}
          open
          onClose={() => setModal(null)}
          onInsertMarkdown={insertAttachmentMarkdown}
        />
      )}
      {takeover && props.takeoverContainer
        ? createPortal(takeover, props.takeoverContainer)
        : takeover}
    </>
  )
}

interface ComposerOccupantProps {
  state: ComposerState
  wsId: string
  chatId: string
  providerLabel: string
  terminalWait?: AgentTerminalWait
  onOpenTerminal: () => void
  onStop?: () => void
}

function ComposerOccupant({ state, ...props }: ComposerOccupantProps) {
  const answerTerminalWait = useAnswerTerminalWait(props.wsId, props.chatId)
  switch (state.kind) {
    case 'signpost':
      return (
        <ComposerSignpost
          reason={state.reason}
          message={state.message}
          onOpenTerminal={props.onOpenTerminal}
          answers={props.terminalWait?.answers}
          onAnswer={answerTerminalWait}
          onStop={props.onStop}
        />
      )
    case 'choices':
      return (
        <ComposerChoiceCarousel
          asks={state.asks}
          wsId={props.wsId}
          chatId={props.chatId}
          providerLabel={props.providerLabel}
          onOpenTerminal={props.onOpenTerminal}
        />
      )
    default:
      return null
  }
}
