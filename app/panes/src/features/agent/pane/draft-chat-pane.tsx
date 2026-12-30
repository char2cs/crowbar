import {
  useRef,
  useState,
  type ChangeEvent,
  type CSSProperties,
  type Dispatch,
  type DragEvent,
  type KeyboardEvent,
  type MouseEvent,
  type ReactNode,
  type RefObject,
  type SetStateAction,
} from 'react'
import type { PermissionLevel } from '@/core/entities/wire/chat/permission-level'
import { promoteDraftThread } from '@/components/layout/draft/draft-promote'
import { useDraftSendingStore } from '@/features/agent/lib/chat/draft-chat'
import { Button } from '@/components/ui/button/button'
import { DndScope } from '@/features/agent/chat/dock/dnd-scope'
import { isPipSendKey, isSendKey } from '@/features/agent/chat/keyboard/send-key'
import { useNewThreadGreeting } from '@/features/agent/hooks/pane/use-new-thread-greeting'
import { ComposerActionButton } from '@/features/agent/composer/field/composer-action-button'
import { DraftAttachments } from '@/features/agent/composer/attach/staged/draft-attachments'
import { NewThreadFooter } from '@/features/agent/composer/new-thread-footer/new-thread-footer'
import { FlowBadge } from '@/features/agent/composer/flow/flow-badge'
import { useBoxFlow } from '@/features/agent/composer/flow/flow-feed'
import { LIMIT_MB } from '@/features/agent/composer/attach/staged/attach-staged'
import {
  holdDraftFiles,
  useDraftFilesStore,
  type DraftFile,
} from '@/features/agent/composer/draft/persist/draft-file'
import {
  NO_PICK,
  pickForDraft,
  useDraftPickStore,
  type DraftPick,
} from '@/features/agent/composer/draft/persist/draft-pick'
import { report, UNREACHED } from '@/lib/errors/report'
import { formatChord } from '@/features/keymaps/lib/chord'
import { SEND_DOCUMENT_CHORD } from '@/features/agent/chat/keyboard/send-key'
import { ChatMarkdownEditor } from '@/features/agent/composer/plate/editor/chat-markdown-editor'
import type { ChatMarkdownEditorHandle } from '@/features/agent/composer/plate/editor/chat-markdown-editor-handle'
import { ViewSwitch } from '@/features/agent/controls/view-switch'
import {
  defaultProvider,
  providerCanStartOnTerminal,
} from '@/features/agent/api/provider/agent-providers-api'
import { IS_MOBILE } from '@/lib/shell/platform'
import { SelectionCluster } from '@/features/agent/controls/provider/selection-cluster'
import { usePaneProviders } from '@/features/agent/hooks/pane/use-pane-providers'
import { useDraftFit } from '@/features/agent/hooks/prompt-assist/use-draft-fit'
import type { ComposerSurface } from '@/features/agent/lib/selection/composer-surface'
import type { ChatPlacement } from '@/features/panes/types/chat-placement'
import { PlusIcon } from '@/features/agent/agent-icons'
import { refusal } from '@/features/agent/stores/outbox/outbox'
import { CHROME_ROW_HEIGHT_PX } from '@/lib/shell/chrome-metrics'
import { useTauriFileDrop } from '@/features/file-system/tauri-file-drop'
import { fileNameOf } from '@/lib/shell/desktop-file-upload'
import { isImeKey } from '@/lib/interaction/is-ime-key'
import { scrollbarLane } from '@/features/agent/chat/view/scrollbar-width'
import { pressOnEmptySpace } from '@/features/agent/pane/state/use-pane-actions'

interface DraftChatPaneProps {
  paneId: string
  chatId: string
  wsId: string
  hostId: string
  isActive: boolean
  isVisible: boolean
  surface: ComposerSurface
  belowOverlayHeader: boolean
  onDismiss?: () => void
  onHeight?: (height: number) => void
}

const HEADER_GAP_PX = 8
const BELOW_OVERLAY_HEADER = {
  '--agent-header-clearance': `${CHROME_ROW_HEIGHT_PX + HEADER_GAP_PX}px`,
} as CSSProperties

const NO_FILES: DraftFile[] = []
const FLOW_UNAVAILABLE =
  'This flow isn’t available, so nothing can be sent. Check that its extension is on.'
const BYTES_PER_KB = 1024
const LIMIT_BYTES = LIMIT_MB * BYTES_PER_KB * BYTES_PER_KB

type EditorRef = RefObject<ChatMarkdownEditorHandle | null>

const tooLarge = (file: DraftFile) => file instanceof File && file.size > LIMIT_BYTES

function useDraftAttachments(
  { chatId, sending }: { chatId: string; sending: boolean },
  setError: (error: string) => void,
) {
  const files = useDraftFilesStore((s) => s[chatId]) ?? NO_FILES

  const attach = (chosen: DraftFile[]) => {
    if (sending) return
    const held = useDraftFilesStore.getState()[chatId] ?? NO_FILES
    const oversize = chosen.find(tooLarge)
    setError(oversize ? `${oversize.name} is too large, the limit is ${LIMIT_MB} MB` : '')
    holdDraftFiles(chatId, [...held, ...chosen.filter((file) => !tooLarge(file))])
  }

  const detach = (index: number) => {
    if (sending) return
    const kept = files.filter((_, at) => at !== index)
    holdDraftFiles(chatId, kept)
  }

  const attachPaths = (paths: string[]) =>
    attach(paths.map((path) => ({ path, name: fileNameOf(path) })))

  return { files, attach, attachPaths, detach }
}

function useDraftPromotion(
  { paneId, chatId }: Pick<DraftChatPaneProps, 'paneId' | 'chatId'>,
  pick: DraftPick,
) {
  const flow = useBoxFlow(paneId)
  const [triedWithoutFlow, setTriedWithoutFlow] = useState(false)
  const sending = useDraftSendingStore((s) => s[chatId]) ?? false
  const [error, setError] = useState('')
  const attachments = useDraftAttachments({ chatId, sending }, setError)
  const { files } = attachments

  const send = (raw: string, placement?: ChatPlacement) => {
    const prompt = raw.trim()
    const nothingToSend = !prompt && files.length === 0
    if (nothingToSend || sending) return
    if (flow.missing) return setTriedWithoutFlow(true)
    const refused = refusal(prompt)
    setError(refused ?? '')
    if (refused) return
    const message = { ...pick, files, placement, text: prompt }
    void promoteDraftThread(paneId, message).catch((err: unknown) =>
      report(err, { action: 'Could not start that thread', fallback: UNREACHED }),
    )
  }

  const openTerminal = () => {
    if (sending) return
    const prompt = { ...pick, files, presentation: 'terminal' as const, text: '' }
    void promoteDraftThread(paneId, prompt)
  }

  const refusedByFlow = flow.gone || (triedWithoutFlow && flow.missing)
  const note = refusedByFlow ? FLOW_UNAVAILABLE : error
  return { flow, sending, error: note, send, openTerminal, ...attachments }
}

function dismissOnEscape(event: KeyboardEvent, onDismiss: (() => void) | undefined) {
  if (event.key !== 'Escape' || event.defaultPrevented) return
  if (!isImeKey(event.nativeEvent)) onDismiss?.()
}

function takeDroppedFiles(event: DragEvent, take?: (files: File[]) => void) {
  if (!event.dataTransfer.types.includes('Files')) return
  event.preventDefault()
  take?.(Array.from(event.dataTransfer.files))
}

function useDraftSurface(props: DraftChatPaneProps) {
  const editorRef = useRef<ChatMarkdownEditorHandle>(null)
  const surfaceRef = useRef<HTMLElement>(null)
  const [hasText, setHasText] = useState(false)
  const [entrance] = useState(props.surface === 'welcome')
  const pick = useDraftPickStore((s) => s[props.chatId]) ?? NO_PICK
  const draft = useDraftPromotion(props, pick)
  const greeting = useNewThreadGreeting(props)
  useTauriFileDrop(surfaceRef, draft.attachPaths)
  return { editorRef, surfaceRef, hasText, setHasText, entrance, pick, draft, greeting }
}

function footerOf({ paneId, chatId, isVisible }: DraftChatPaneProps, editorRef: EditorRef) {
  return (
    <NewThreadFooter
      paneId={paneId}
      draftId={chatId}
      visible={isVisible}
      onSettled={() => editorRef.current?.focus()}
    />
  )
}

function contributionsOf(
  props: DraftChatPaneProps,
  editorRef: EditorRef,
  { flow, fields }: ReturnType<typeof useBoxFlow>,
) {
  return (
    <>
      {flow && <FlowBadge paneId={props.paneId} flow={flow} />}
      {fields && footerOf(props, editorRef)}
    </>
  )
}

export function DraftChatPane(props: DraftChatPaneProps) {
  const { editorRef, surfaceRef, hasText, setHasText, entrance, pick, draft, greeting } =
    useDraftSurface(props)

  return (
    <section
      ref={surfaceRef}
      className="agent-chat agent-chat-pane chat new-thread"
      aria-label="Agent chat"
      data-surface={props.surface}
      data-entrance={entrance || undefined}
      style={props.belowOverlayHeader ? BELOW_OVERLAY_HEADER : undefined}
      onKeyDown={(event) => dismissOnEscape(event, draft.sending ? undefined : props.onDismiss)}
      onDragOver={(event) => takeDroppedFiles(event)}
      onDrop={(event) => takeDroppedFiles(event, draft.attach)}
    >
      <div role="group" aria-label="New thread" className="thread-card">
        <DraftDocument
          focused={props.isActive}
          editorRef={editorRef}
          chatId={props.chatId}
          greeting={draft.flow.flow?.question ?? greeting}
          onHasText={setHasText}
          draft={draft}
          onHeight={props.surface === 'modal' ? props.onHeight : undefined}
        />
        <DraftBar
          footer={contributionsOf(props, editorRef, draft.flow)}
          wsId={props.wsId}
          hostId={props.hostId}
          pick={pick}
          onPick={(change) => pickForDraft(props.chatId, change)}
          draft={draft}
          hasText={hasText}
          onSend={() => draft.send(editorRef.current?.getMarkdown() ?? '')}
        />
      </div>
    </section>
  )
}

function DraftDocument({
  focused,
  editorRef,
  chatId,
  greeting,
  onHasText,
  draft,
  onHeight,
}: {
  focused: boolean
  editorRef: EditorRef
  chatId: string
  greeting: string
  onHasText: Dispatch<SetStateAction<boolean>>
  draft: ReturnType<typeof useDraftPromotion>
  onHeight: DraftChatPaneProps['onHeight']
}) {
  const sheetRef = useDraftFit(onHeight)
  const handleKeyDown = (event: KeyboardEvent<HTMLDivElement>, readMarkdown: () => string) => {
    const pip = isPipSendKey(event)
    if (!pip && !isSendKey(event)) return
    event.preventDefault()
    draft.send(readMarkdown(), pip ? 'pip' : undefined)
  }
  const focusFromEmptySpace = (event: MouseEvent<HTMLDivElement>) => {
    const area = event.currentTarget
    const lane = scrollbarLane(area.offsetWidth - area.clientWidth)
    const onScrollbar = event.target === area && event.nativeEvent.offsetX > area.offsetWidth - lane
    if (onScrollbar) return
    const empty = [area, area.firstElementChild, area.querySelector('.thread-files')]
    pressOnEmptySpace(event, empty, () => editorRef.current?.focus())
  }
  return (
    <div role="presentation" className="thread-doc" onMouseDown={focusFromEmptySpace}>
      <div ref={sheetRef} className="thread-sheet">
        <DndScope>
          <ChatMarkdownEditor
            ref={editorRef}
            placeholder={greeting}
            ariaLabel="New thread"
            persistAs={chatId}
            locked={draft.sending}
            onAttachFiles={draft.attach}
            autoFocus={focused}
            document
            onShapeChange={(shape) => onHasText(!shape.empty)}
            onKeyDown={handleKeyDown}
            className="blk"
          />
        </DndScope>
        <DraftAttachments files={draft.files} onRemove={draft.detach} />
      </div>
    </div>
  )
}

function DraftBar({
  footer,
  draft,
  hasText,
  onSend,
  ...selection
}: {
  footer: ReactNode
  wsId: string
  hostId: string
  pick: DraftPick
  onPick: (change: Partial<DraftPick>) => void
  draft: ReturnType<typeof useDraftPromotion>
  hasText: boolean
  onSend: () => void
}) {
  return (
    <>
      {draft.error && (
        <p className="meta composer-note" role="alert">
          {draft.error}
        </p>
      )}
      <div className="thread-bar" data-touch={IS_MOBILE || undefined}>
        <DraftSelection
          {...selection}
          sending={draft.sending}
          onOpenTerminal={draft.openTerminal}
        />
        {footer}
        <span className="thread-actions">
          <AttachButton disabled={draft.sending} onChoose={draft.attach} />
          <ComposerActionButton
            idleLabel="Start thread"
            sendKeys={formatChord(SEND_DOCUMENT_CHORD)}
            hasText={(hasText || draft.files.length > 0) && !draft.sending}
            working={false}
            canStop={false}
            sending={draft.sending}
            sendBlockedReason={draft.flow.gone ? FLOW_UNAVAILABLE : undefined}
            onSend={onSend}
          />
        </span>
      </div>
    </>
  )
}

function AttachButton({
  disabled,
  onChoose,
}: {
  disabled: boolean
  onChoose: (files: File[]) => void
}) {
  const inputRef = useRef<HTMLInputElement>(null)
  const chosen = (event: ChangeEvent<HTMLInputElement>) => {
    onChoose(Array.from(event.target.files ?? []))
    event.target.value = ''
  }
  return (
    <>
      <Button
        variant="ghost"
        size="icon-xs"
        className="plusbtn rounded-full"
        aria-label="Attach"
        tooltip="Attach"
        disabled={disabled}
        onClick={() => inputRef.current?.click()}
      >
        <PlusIcon />
      </Button>
      <input
        ref={inputRef}
        type="file"
        multiple
        hidden
        aria-label="Attach files"
        onChange={chosen}
      />
    </>
  )
}

function DraftSelection({
  wsId,
  hostId,
  pick,
  onPick,
  sending,
  onOpenTerminal,
}: {
  wsId: string
  hostId: string
  pick: DraftPick
  onPick: (change: Partial<DraftPick>) => void
  sending: boolean
  onOpenTerminal: () => void
}) {
  const providers = usePaneProviders(hostId)
  const provider = defaultProvider(providers, pick.provider)
  const draft = {
    hostId,
    level: pick.permissionLevel,
    onPick: (permissionLevel: PermissionLevel) => onPick({ permissionLevel }),
  }
  const startsOnTerminal = providerCanStartOnTerminal(provider) && provider?.hasTerminal
  return (
    <>
      <SelectionCluster
        provider={provider}
        providers={providers}
        model={pick.model}
        effort={pick.effort}
        reportedModel={provider?.defaultModel}
        switchDisabled={sending}
        permission={{ wsId, chatId: '', levels: provider?.permissionLevels, draft }}
        onSelectionChange={(next, model, effort) => onPick({ provider: next, model, effort })}
      />
      {IS_MOBILE && startsOnTerminal && (
        <ViewSwitch
          presentation="chat"
          handoverBlocked={sending}
          onSelect={(next) => next === 'terminal' && onOpenTerminal()}
        />
      )}
    </>
  )
}
