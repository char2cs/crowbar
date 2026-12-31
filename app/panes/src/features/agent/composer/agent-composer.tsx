import type {
  DragEvent,
  KeyboardEvent,
  MouseEvent,
  ReactNode,
  Ref,
  RefCallback,
  RefObject,
} from 'react'
import { useCallback, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import type { AgentTerminalWait } from '@/core/entities/wire/chat/agent-terminal-wait'
import { useAnswerTerminalWait } from '@/features/agent/hooks/use-answer-terminal-wait'
import { useAttachFollow } from '@/features/agent/composer/slot/use-attach-follow'
import { AttachFileModal } from '@/features/agent/composer/attach/picker/attach-file-modal'
import { AddSheet } from '@/features/agent/composer/attach/picker/add-sheet'
import { useShellDraws } from '@/lib/shell/sheet/shell-sheets'
import { ComposerChoiceCarousel } from '@/features/agent/composer/choice/composer-choice-carousel'
import { pressOnEmptySpace } from '@/features/agent/pane/state/use-pane-actions'
import { takesWordsInstead } from '@/features/agent/composer/choice/ask/refusal'
import { ComposerField } from '@/features/agent/composer/field/composer-field'
import { CompactionRain } from '@/features/agent/composer/field/compaction-rain'
import { ComposerHandle } from '@/features/agent/composer/composer-handle'
import { ComposerSignpost } from '@/features/agent/composer/signpost/composer-signpost'
import type { CaretEdges } from '@/features/agent/composer/plate/caret-edges'
import type { ChatMarkdownEditorHandle } from '@/features/agent/composer/plate/editor/chat-markdown-editor-handle'
import type { ComposerShape } from '@/features/agent/composer/plate/shape/composer-shape'
import type { ShapeOrigin } from '@/features/agent/composer/plate/shape/shape-origin'
import { ComposerPlusButton } from '@/features/agent/composer/attach/picker/composer-plus-button'
import {
  acceptsTyping,
  OFFLINE_SEND_REASON,
  resolveComposerState,
  type ComposerState,
} from '@/features/agent/composer/draft/composer-state'
import { AgentEmptyDocument } from '@/features/agent/chat/empty/agent-empty-document'
import type { AgentEmptyDocumentHandle } from '@/features/agent/chat/empty/agent-empty-document-handle'
import { isAttachShortcut } from '@/features/agent/composer/attach/picker/plus-menu'
import { watchPillShape } from '@/features/agent/composer/pill-shape'
import { isCoarsePointer, useCoarsePointer } from '@/lib/interaction/coarse-pointer'
import { useAttachmentUpload } from '@/features/agent/composer/attach/use-attachment-upload'
import { useFileDrop } from '@/features/file-system/file-drop'
import { useKeyboardTarget } from '@/features/agent/composer/field/use-keyboard-target'
import { report } from '@/lib/errors/report'
import { UserFacingError } from '@/lib/errors/user-facing-error'
import type { AskItem } from '@/features/agent/stores/item/work/ask-item'

interface AgentComposerProps {
  wsId: string
  chatId: string
  asks: AskItem[]
  providerLabel: string
  live: boolean
  offline?: boolean
  working: boolean
  takesMidTurn?: boolean
  compacting: boolean
  sending: boolean
  locked?: boolean
  submitUnavailable: boolean
  terminalWait?: AgentTerminalWait
  feedError?: string
  canStop: boolean

  placement: typeof DOCUMENT | 'dock'
  focused: boolean
  greeting: string
  editorRef: RefObject<ChatMarkdownEditorHandle | null>
  slashOpen: boolean
  onShapeChange: (shape: ComposerShape, origin: ShapeOrigin) => void
  onKeyDown: (
    event: KeyboardEvent<HTMLDivElement>,
    readMarkdown: () => string,
    caret: CaretEdges,
    shape: ComposerShape,
  ) => void
  onSend: () => void
  onStop: () => void
  onRestoreStash?: () => void
  onOpenTerminal: () => void
  controls?: ReactNode
  banner?: ReactNode
  headerClearancePx?: number
  documentRef?: Ref<AgentEmptyDocumentHandle>
  surface?: HTMLElement | null
}

const DOCUMENT = 'document'
const TOUCH_RAIN_WIDTH_PX = 330
const WIDE_RAIN_WIDTH_PX = 720

const LOCKED_DROP = 'This message is still being sent. Drop the file again in a moment.'

function refuseLockedDrop() {
  report(new UserFacingError(LOCKED_DROP), { action: 'Could not attach that file' })
}

function useComposerShape(onShapeChange: AgentComposerProps['onShapeChange']) {
  const [empty, setEmpty] = useState(true)
  const handleShape = useCallback(
    (shape: ComposerShape, origin: ShapeOrigin) => {
      setEmpty(shape.empty)
      onShapeChange(shape, origin)
    },
    [onShapeChange],
  )
  return { empty, handleShape }
}

function useEditorInserts(editorRef: AgentComposerProps['editorRef']) {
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
  return { insertAttachmentMarkdown, insertPendingImage, settlePendingImage }
}

function preventFileDragOver(e: DragEvent) {
  if (e.dataTransfer.types.includes('Files')) e.preventDefault()
}

function useFileDrops(props: AgentComposerProps) {
  const { locked = false } = props
  const inserts = useEditorInserts(props.editorRef)
  useAttachFollow(inserts.insertAttachmentMarkdown)
  const { uploadAndInsert } = useAttachmentUpload({
    wsId: props.wsId,
    chatId: props.chatId,
    onInsert: inserts.insertAttachmentMarkdown,
    onInsertPendingImage: inserts.insertPendingImage,
    onSettlePendingImage: inserts.settlePendingImage,
  })
  const handleFileDrop = useCallback(
    (paths: string[]) => {
      if (locked) return refuseLockedDrop()
      for (const path of paths) void uploadAndInsert({ path })
    },
    [locked, uploadAndInsert],
  )
  const dropTarget = useFileDrop({ current: props.surface ?? null }, handleFileDrop) && !locked
  const attachFiles = (files: File[]) => {
    for (const file of files) void uploadAndInsert({ file })
  }
  const onDrop = (e: DragEvent) => {
    if (!e.dataTransfer.types.includes('Files')) return
    e.preventDefault()
    if (locked) return refuseLockedDrop()
    attachFiles(Array.from(e.dataTransfer.files))
  }
  return { ...inserts, attachFiles, dropTarget, onDragOver: preventFileDragOver, onDrop }
}

function isDocument(props: Pick<AgentComposerProps, 'placement'>): boolean {
  return props.placement === DOCUMENT
}

function placeholderOf(props: AgentComposerProps): string {
  if (isDocument(props)) return props.greeting
  if (props.asks.length > 0) return 'Or say what to do instead'
  if (props.working || props.sending) {
    return props.takesMidTurn ? 'Send a follow-up…' : 'Queue a follow-up…'
  }
  return isCoarsePointer() ? 'Ask for a change…' : 'Ask for a change, or type / for commands'
}

type Drops = ReturnType<typeof useFileDrops>
type Shape = ReturnType<typeof useComposerShape>

interface ComposerBodyProps {
  props: AgentComposerProps
  shape: Shape
  plusButton: ReactNode
  sendBlockedReason: string | undefined
  docRef: RefObject<HTMLDivElement | null>
}

function ComposerFooter({
  props,
  shape,
  plusButton,
  sendBlockedReason,
  docRef,
}: ComposerBodyProps) {
  const { locked = false } = props
  if (isDocument(props)) {
    return (
      <AgentEmptyDocument
        ref={props.documentRef}
        docRef={docRef}
        hasText={!shape.empty}
        controls={props.controls}
        attach={plusButton}
        working={props.working}
        takesMidTurn={props.takesMidTurn}
        canStop={props.canStop}
        sending={props.sending}
        locked={locked}
        sendBlockedReason={sendBlockedReason}
        onSubmit={props.onSend}
        onStop={props.onStop}
        headerClearancePx={props.headerClearancePx}
        banner={props.banner}
      />
    )
  }
  return (
    <ComposerHandle
      hasText={!shape.empty && !locked}
      working={props.working}
      takesMidTurn={props.takesMidTurn}
      canStop={props.canStop}
      sending={props.sending || locked}
      sendBlockedReason={sendBlockedReason}
      onSend={props.onSend}
      onStop={props.onStop}
      attach={plusButton}
    />
  )
}

function ComposerEditor({
  props,
  shape,
  fieldBoxRef,
}: Pick<ComposerPillProps, 'props' | 'shape' | 'fieldBoxRef'>) {
  return (
    <div ref={fieldBoxRef} className={isDocument(props) ? 'doc' : undefined}>
      <ComposerField
        ref={props.editorRef}
        wsId={props.wsId}
        chatId={props.chatId}
        placement={props.placement}
        placeholder={placeholderOf(props)}
        locked={props.locked ?? false}
        expanded={props.slashOpen}
        controls={props.slashOpen ? 'agent-skill-picker' : undefined}
        onShapeChange={shape.handleShape}
        onKeyDown={props.onKeyDown}
      />
    </div>
  )
}

interface ComposerPillProps extends ComposerBodyProps {
  fieldBoxRef: RefCallback<HTMLDivElement>
  drops: Drops
  input: boolean
  onAttachShortcut: (e: KeyboardEvent) => void
}

function ComposerPill(pill: ComposerPillProps) {
  const { props, shape, drops } = pill
  const document = isDocument(props)
  const touch = useCoarsePointer()
  const focusFromEmptySpace = (event: MouseEvent) =>
    pressOnEmptySpace(event, [event.currentTarget, pill.docRef.current], () =>
      props.editorRef.current?.focus(),
    )
  return (
    <div
      role="presentation"
      hidden={!pill.input}
      data-testid={document ? 'agent-empty-document' : undefined}
      className={document ? 'docwrap' : 'pill'}
      data-touch={touch || undefined}
      onKeyDown={pill.onAttachShortcut}
      onMouseDown={document && touch ? focusFromEmptySpace : undefined}
      onDragOver={drops.onDragOver}
      onDrop={drops.onDrop}
    >
      <div className="contents" inert={props.locked ?? false}>
        {!document && props.compacting && (
          <CompactionRain width={touch ? TOUCH_RAIN_WIDTH_PX : WIDE_RAIN_WIDTH_PX} />
        )}
        <ComposerEditor props={props} shape={shape} fieldBoxRef={pill.fieldBoxRef} />
        <ComposerFooter {...pill} />
      </div>
    </div>
  )
}

function composerStateOf(props: AgentComposerProps): ComposerState {
  return resolveComposerState({
    live: props.live,
    offline: props.offline,
    submitUnavailable: props.submitUnavailable,
    terminalWait: props.terminalWait,
    compacting: props.compacting,
    asks: props.asks,
    feedError: props.feedError,
  })
}

function messageActions({ editorRef, onRestoreStash }: AgentComposerProps) {
  return {
    onMentionFile: () => editorRef.current?.insertTrigger('@'),
    onStartCommand: () => editorRef.current?.startCommand(),
    onRestoreStash,
  }
}

function PlusButton({ props, drops, onAttach }: PlusButtonProps) {
  return (
    <ComposerPlusButton
      onOpenAttachFile={onAttach}
      onFiles={drops.attachFiles}
      {...messageActions(props)}
    />
  )
}

interface PlusButtonProps {
  props: AgentComposerProps
  drops: Drops
  onAttach: () => void
}

function AttachDialog({
  props,
  drops,
  onClose,
}: Omit<PlusButtonProps, 'onAttach'> & { onClose: () => void }) {
  const isShellDrawn = useShellDraws('add')
  const target = {
    wsId: props.wsId,
    chatId: props.chatId,
    onClose,
    onInsertMarkdown: drops.insertAttachmentMarkdown,
  }
  if (isShellDrawn) return <AddSheet {...target} {...messageActions(props)} />
  return <AttachFileModal {...target} open />
}

function useFieldBox(placement: AgentComposerProps['placement']) {
  const docRef = useRef<HTMLDivElement>(null)
  const fieldBoxRef = useCallback(
    (box: HTMLDivElement | null) => {
      docRef.current = box
      const docked = box && placement !== DOCUMENT
      return docked ? watchPillShape(box) : undefined
    },
    [placement],
  )
  return { docRef, fieldBoxRef }
}

function useBox(props: AgentComposerProps, state: ReturnType<typeof composerStateOf>) {
  const touch = useCoarsePointer()
  if (isDocument(props)) return { input: true, isOccupied: false }
  const answersInWords = touch && state.kind === 'choices' && takesWordsInstead(state.asks)
  const isReading = acceptsTyping(state)
  return { input: isReading || answersInWords, isOccupied: !isReading }
}

export function AgentComposer(props: AgentComposerProps) {
  const [attachOpen, setAttachOpen] = useState(false)
  const { docRef, fieldBoxRef } = useFieldBox(props.placement)
  const shape = useComposerShape(props.onShapeChange)
  const drops = useFileDrops(props)
  const state = composerStateOf(props)
  const { input, isOccupied } = useBox(props, state)
  useKeyboardTarget(props.focused && input ? props.editorRef : null)
  const openAttach = () => setAttachOpen(true)
  const plusButton = <PlusButton props={props} drops={drops} onAttach={openAttach} />
  const onAttachShortcut = (e: KeyboardEvent) => {
    if (!isAttachShortcut(e)) return
    e.preventDefault()
    openAttach()
  }
  const sendBlockedReason = state.kind === 'offline' ? OFFLINE_SEND_REASON : undefined
  const pill = {
    props,
    shape,
    plusButton,
    sendBlockedReason,
    docRef,
    fieldBoxRef,
    drops,
    input,
    onAttachShortcut,
  }
  return (
    <>
      {isOccupied && (props.banner ?? <ComposerOccupant state={state} {...occupantOf(props)} />)}
      <ComposerPill {...pill} />
      {attachOpen && (
        <AttachDialog props={props} drops={drops} onClose={() => setAttachOpen(false)} />
      )}
      {drops.dropTarget && props.surface && createPortal(<DropOutline />, props.surface)}
    </>
  )
}

function DropOutline() {
  return <div className="drop-outline" data-drop-outline aria-hidden />
}

function occupantOf(props: AgentComposerProps) {
  const stoppable = (props.working || props.sending) && props.canStop
  return {
    wsId: props.wsId,
    chatId: props.chatId,
    providerLabel: props.providerLabel,
    terminalWait: props.terminalWait,
    onOpenTerminal: props.onOpenTerminal,
    onStop: stoppable ? props.onStop : undefined,
  }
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
