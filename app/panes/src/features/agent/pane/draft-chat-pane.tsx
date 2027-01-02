import {
  useEffect,
  useRef,
  useState,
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
import { tellMessageBoxRoom } from '@/features/agent/chat/dock/message-box-room'
import { DndScope } from '@/features/agent/chat/dock/dnd-scope'
import { isPipSendKey, isSendKey } from '@/features/agent/chat/keyboard/send-key'
import { useNewThreadGreeting } from '@/features/agent/hooks/pane/use-new-thread-greeting'
import { DraftActions } from '@/features/agent/composer/attach/add/draft-actions'
import { DraftAttachments } from '@/features/agent/composer/attach/staged/draft-attachments'
import { NewThreadFooter } from '@/features/agent/composer/new-thread-footer/new-thread-footer'
import { PlaceChip } from '@/features/agent/composer/new-thread-footer/place-chip'
import { LIMIT_MB } from '@/features/agent/composer/attach/staged/attach-staged'
import {
  changeDraftFiles,
  openDraftFiles,
  useDraftFiles,
  type DraftFile,
} from '@/features/agent/composer/draft/persist/draft-file'
import {
  pickForDraft,
  useDraftPick,
  type DraftPick,
} from '@/features/agent/composer/draft/persist/draft-pick'
import { report, UNREACHED } from '@/lib/errors/report'
import { ChatMarkdownEditor } from '@/features/agent/composer/plate/editor/chat-markdown-editor'
import type { ChatMarkdownEditorHandle } from '@/features/agent/composer/plate/editor/chat-markdown-editor-handle'
import { ViewSwitch } from '@/features/agent/controls/view-switch'
import {
  defaultProvider,
  providerCanStartOnTerminal,
} from '@/features/agent/api/provider/agent-providers-api'
import { isPhone } from '@/lib/shell/platform'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { ComposerShape } from '@/features/agent/composer/plate/shape/composer-shape'
import { handlePickerKey } from '@/features/agent/chat/keyboard/composer-keys'
import { goneThreadRefusal } from '@/features/agent/chat/send/gone-thread'
import { usePlaceMention } from '@/features/agent/hooks/prompt-assist/use-place-mention'
import { ChatMarkdownAssetProvider } from '@/features/agent/composer/plate/attachments/image/chat-markdown-asset-provider'
import { usePlaceCommands } from '@/features/agent/hooks/prompt-assist/use-slash-catalog'
import { DraftPicker } from '@/features/agent/pane/draft-picker'
import { SelectionCluster } from '@/features/agent/controls/provider/selection-cluster'
import { usePaneProviders } from '@/features/agent/hooks/pane/use-pane-providers'
import { useDraftFit } from '@/features/agent/hooks/prompt-assist/use-draft-fit'
import type { ComposerSurface } from '@/features/agent/lib/selection/composer-surface'
import type { ChatPlacement } from '@/features/panes/types/chat-placement'
import { refusal } from '@/features/agent/stores/sending/sending'
import { CHROME_ROW_HEIGHT_PX } from '@/lib/shell/chrome-metrics'
import { useFileDrop } from '@/features/file-system/file-drop'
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
  onPlace?: (folderId: string) => void
  onDismiss?: () => void
  onHeight?: (height: number) => void
}

const HEADER_GAP_PX = 8
const BELOW_OVERLAY_HEADER = {
  '--agent-header-clearance': `${CHROME_ROW_HEIGHT_PX + HEADER_GAP_PX}px`,
} as CSSProperties

const EMPTY_PARTS = '.thread-files'
const NO_FILES: DraftFile[] = []
const BYTES_PER_KB = 1024
const LIMIT_BYTES = LIMIT_MB * BYTES_PER_KB * BYTES_PER_KB

type EditorRef = RefObject<ChatMarkdownEditorHandle | null>
type Place = ReturnType<typeof usePlaceMention>
type Commands = ReturnType<typeof usePlaceCommands>

const tooLarge = (file: DraftFile) => (file.size ?? 0) > LIMIT_BYTES

function useDraftAttachments(
  { chatId, sending }: { chatId: string; sending: boolean },
  setError: (error: string) => void,
) {
  const files = useDraftFiles(chatId) ?? NO_FILES

  useEffect(() => void openDraftFiles(chatId), [chatId])

  const attach = async (chosen: DraftFile[]) => {
    if (sending) return
    const oversize = chosen.find(tooLarge)
    setError(oversize ? `${oversize.name} is too large, the limit is ${LIMIT_MB} MB` : '')
    await changeDraftFiles(chatId, (held) => [...held, ...chosen.filter((file) => !tooLarge(file))])
  }

  const detach = (index: number) => {
    if (sending) return
    void changeDraftFiles(chatId, (held) => held.filter((_, at) => at !== index))
  }

  const attachPaths = (paths: string[]) =>
    attach(paths.map((path) => ({ path, name: fileNameOf(path) })))

  return { files, attach, attachPaths, detach }
}

function useDraftPromotion(
  { paneId, chatId }: Pick<DraftChatPaneProps, 'paneId' | 'chatId'>,
  pick: DraftPick,
) {
  const sending = useDraftSendingStore((s) => s[chatId]) ?? false
  const [error, setError] = useState('')
  const attachments = useDraftAttachments({ chatId, sending }, setError)
  const { files } = attachments

  const send = (raw: string, placement?: ChatPlacement) => {
    const prompt = raw.trim()
    const nothingToSend = !prompt && files.length === 0
    if (nothingToSend || sending) return
    const spaceId = windowPaneStore.getState().panes[paneId]?.draft?.spaceId ?? ''
    const refused = refusal(prompt) ?? goneThreadRefusal(prompt, spaceId) ?? null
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

  return { sending, error, send, openTerminal, ...attachments }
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

function useDraftCommands(hostId: string, pick: DraftPick, place: Place, editorRef: EditorRef) {
  const providers = usePaneProviders(hostId)
  return usePlaceCommands({
    placeId: place.key,
    providerId: defaultProvider(providers, pick.provider)?.id ?? '',
    gap: place.gap,
    editor: () => editorRef.current,
  })
}

function useDraftSurface(props: DraftChatPaneProps) {
  const editorRef = useRef<ChatMarkdownEditorHandle>(null)
  const surfaceRef = useRef<HTMLElement>(null)
  const [hasText, setHasText] = useState(false)
  const [entrance] = useState(props.surface === 'welcome')
  const pick = useDraftPick(props.chatId)
  const draft = useDraftPromotion(props, pick)
  const greeting = useNewThreadGreeting(props)
  const place = usePlaceMention({
    paneId: props.paneId,
    draftId: props.chatId,
    hostId: props.hostId,
    editor: () => editorRef.current,
  })
  useFileDrop(surfaceRef, draft.attachPaths)
  const commands = useDraftCommands(props.hostId, pick, place, editorRef)
  const held = { editorRef, surfaceRef, hasText, setHasText, entrance, pick, draft, greeting }
  return { ...held, place, commands }
}

function footerOf(props: DraftChatPaneProps, editorRef: EditorRef) {
  const { paneId, chatId, isVisible, onPlace } = props
  const onSettled = () => {
    const editor = editorRef.current
    if (!isPhone() || editor?.holdsFocus()) editor?.focus()
  }
  return (
    <div className="thread-fields">
      {isPhone() && <PlaceChip paneId={paneId} onPlace={onPlace} onSettled={onSettled} />}
      <NewThreadFooter paneId={paneId} draftId={chatId} visible={isVisible} onSettled={onSettled} />
    </div>
  )
}

type PaneBound = 'focused' | 'chatId' | 'onHeight'

function DraftWriting({
  pane,
  ...written
}: Omit<DocumentProps, PaneBound> & { pane: DraftChatPaneProps }) {
  const { wsId, chatId, isActive, surface, onHeight } = pane
  return (
    <>
      <ChatMarkdownAssetProvider wsId={written.place.spaceId || wsId}>
        <DraftDocument
          {...written}
          focused={isActive}
          chatId={chatId}
          onHeight={surface === 'modal' ? onHeight : undefined}
        />
      </ChatMarkdownAssetProvider>
      <DraftPicker place={written.place} commands={written.commands} />
    </>
  )
}

export function DraftChatPane(props: DraftChatPaneProps) {
  const { editorRef, draft, hasText, ...page } = useDraftSurface(props)
  return (
    <section
      ref={page.surfaceRef}
      className="agent-chat agent-chat-pane chat new-thread"
      aria-label="Agent chat"
      data-surface={props.surface}
      data-entrance={page.entrance || undefined}
      style={props.belowOverlayHeader ? BELOW_OVERLAY_HEADER : undefined}
      onKeyDown={(event) => dismissOnEscape(event, draft.sending ? undefined : props.onDismiss)}
      onDragOver={(event) => takeDroppedFiles(event)}
      onDrop={(event) => takeDroppedFiles(event, draft.attach)}
    >
      <div role="group" aria-label="New thread" className="thread-card">
        <DraftWriting
          pane={props}
          editorRef={editorRef}
          greeting={page.greeting}
          onHasText={page.setHasText}
          draft={draft}
          place={page.place}
          commands={page.commands}
        />
        <DraftBar
          footer={footerOf(props, editorRef)}
          wsId={props.wsId}
          hostId={props.hostId}
          pick={page.pick}
          onPick={(change) => pickForDraft(props.chatId, change)}
          draft={draft}
          place={page.place}
          commands={page.commands}
          hasText={hasText}
          onSend={() => draft.send(editorRef.current?.getMarkdown() ?? '')}
        />
      </div>
    </section>
  )
}

function focusFromEmptySpace(event: MouseEvent<HTMLDivElement>, editorRef: EditorRef) {
  const area = event.currentTarget
  const lane = scrollbarLane(area.offsetWidth - area.clientWidth)
  const onScrollbar = event.target === area && event.nativeEvent.offsetX > area.offsetWidth - lane
  if (onScrollbar) return
  const empty = [area, area.firstElementChild, ...area.querySelectorAll(EMPTY_PARTS)]
  pressOnEmptySpace(event, empty, () => editorRef.current?.focus())
}

interface DocumentProps {
  focused: boolean
  editorRef: EditorRef
  chatId: string
  greeting: string
  onHasText: Dispatch<SetStateAction<boolean>>
  draft: ReturnType<typeof useDraftPromotion>
  place: Place
  commands: Commands
  onHeight: DraftChatPaneProps['onHeight']
}

function pickerKeys(place: Place, commands: Commands) {
  if (place.mention.open) return { slash: place.picker, selectSlashItem: place.pick }
  return { slash: commands.picker, selectSlashItem: commands.pick }
}

function pickerTakes(event: KeyboardEvent<HTMLDivElement>, place: Place, commands: Commands) {
  const isSendChord = event.key === 'Enter' && (event.metaKey || event.ctrlKey)
  if (isSendChord && !place.mention.open) return false
  return handlePickerKey({ targets: pickerKeys(place, commands), event })
}

function keyDownOf(draft: ReturnType<typeof useDraftPromotion>, place: Place, commands: Commands) {
  return (event: KeyboardEvent<HTMLDivElement>, readMarkdown: () => string) => {
    if (pickerTakes(event, place, commands)) return
    const pip = isPipSendKey(event)
    if (!pip && !isSendKey(event)) return
    event.preventDefault()
    draft.send(readMarkdown(), pip ? 'pip' : undefined)
  }
}

function shapeNoter(onHasText: DocumentProps['onHasText'], place: Place, commands: Commands) {
  return (shape: ComposerShape) => {
    onHasText(!shape.empty)
    place.noteShape(shape)
    commands.noteShape(shape)
  }
}

function DraftDocument({
  focused,
  editorRef,
  chatId,
  greeting,
  onHasText,
  draft,
  place,
  commands,
  onHeight,
}: DocumentProps) {
  const sheetRef = useDraftFit(onHeight)
  const noteShape = shapeNoter(onHasText, place, commands)
  return (
    <div
      role="presentation"
      className="thread-doc"
      onMouseDown={(event) => focusFromEmptySpace(event, editorRef)}
    >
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
            onShapeChange={noteShape}
            onKeyDown={keyDownOf(draft, place, commands)}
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
  place,
  commands,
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
  place: Place
  commands: Commands
  hasText: boolean
  onSend: () => void
}) {
  const touch = isPhone()
  return (
    <>
      {draft.error && (
        <p className="meta composer-note" role="alert">
          {draft.error}
        </p>
      )}
      <div ref={tellMessageBoxRoom} className="thread-bar" data-touch={touch || undefined}>
        <DraftSelection
          {...selection}
          sending={draft.sending}
          onOpenTerminal={draft.openTerminal}
        />
        {footer}
        <DraftActions
          hostId={selection.hostId}
          sending={draft.sending}
          hasContent={hasText || draft.files.length > 0}
          onAttach={draft.attach}
          onMentionFile={place.offerFiles}
          onMentionThread={place.offerThreads}
          onStartCommand={commands.offer}
          onSend={onSend}
        />
      </div>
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
  const touch = isPhone()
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
      {touch && startsOnTerminal && (
        <ViewSwitch
          presentation="chat"
          handoverBlocked={sending}
          onSelect={(next) => next === 'terminal' && onOpenTerminal()}
        />
      )}
    </>
  )
}
