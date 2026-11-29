import {
  useEffect,
  useRef,
  useState,
  type ChangeEvent,
  type CSSProperties,
  type Dispatch,
  type KeyboardEvent,
  type RefObject,
  type SetStateAction,
} from 'react'
import type { PermissionLevel } from '@/features/agent/api/agent-providers-api'
import { promoteDraftThread } from '@/components/layout/draft-promote'
import { useDraftSendingStore } from '@/components/layout/draft-thread'
import { Button } from '@/components/ui/button'
import { isSendKey } from '@/features/agent/chat/lib/send-key'
import { newThreadGreeting } from '@/features/agent/chat/new-thread-greeting'
import { ComposerActionButton } from '@/features/agent/composer/composer-action-button'
import { DraftAttachments } from '@/features/agent/composer/draft-attachments'
import { LIMIT_MB } from '@/features/agent/composer/lib/attach-staged'
import { holdDraftFiles, useDraftFilesStore } from '@/features/agent/composer/lib/draft-files'
import {
  NO_PICK,
  pickForDraft,
  useDraftPickStore,
  type DraftPick,
} from '@/features/agent/composer/lib/draft-pick'
import { readDraft, writeDraft } from '@/features/agent/composer/lib/draft-persistence'
import {
  ChatMarkdownEditor,
  type ChatMarkdownEditorHandle,
} from '@/features/agent/composer/plate/chat-markdown-editor'
import { ViewSwitch } from '@/features/agent/controls/view-switch'
import { providerCanStartOnTerminal } from '@/features/agent/api/agent-providers-api'
import { IS_MOBILE } from '@/utils/platform'
import { SelectionCluster } from '@/features/agent/controls/selection-cluster'
import { usePaneProviders } from '@/features/agent/hooks/use-pane-providers'
import type { ComposerSurface } from '@/features/agent/lib/composer-surface'
import { PlusIcon } from '@/features/agent/shared/agent-icons'
import { refusal } from '@/features/agent/stores/lib/outbox'
import { CHROME_ROW_HEIGHT_PX } from '@/lib/chrome-metrics'
import { isImeKey } from '@/lib/is-ime-key'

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
}

const BELOW_OVERLAY_HEADER = {
  '--agent-header-clearance': `${CHROME_ROW_HEIGHT_PX + 8}px`,
} as CSSProperties

const NO_FILES: File[] = []
const LIMIT_BYTES = LIMIT_MB * 1024 * 1024

type EditorRef = RefObject<ChatMarkdownEditorHandle | null>

function useDraftAttachments(
  { chatId, sending }: { chatId: string; sending: boolean },
  setError: (error: string) => void,
) {
  const files = useDraftFilesStore((s) => s[chatId]) ?? NO_FILES

  const attach = (chosen: File[]) => {
    const oversize = chosen.find((file) => file.size > LIMIT_BYTES)
    setError(oversize ? `${oversize.name} is too large, the limit is ${LIMIT_MB} MB` : '')
    holdDraftFiles(chatId, [...files, ...chosen.filter((file) => file.size <= LIMIT_BYTES)])
  }

  const detach = (index: number) => {
    if (sending) return
    const kept = files.filter((_, at) => at !== index)
    holdDraftFiles(chatId, kept)
  }

  return { files, attach, detach }
}

function useDraftPromotion(
  { paneId, chatId }: Pick<DraftChatPaneProps, 'paneId' | 'chatId'>,
  editorRef: EditorRef,
  pick: DraftPick,
) {
  const sending = useDraftSendingStore((s) => s[chatId]) ?? false
  const [error, setError] = useState('')
  const attachments = useDraftAttachments({ chatId, sending }, setError)
  const { files } = attachments
  const typedSince = () => readDraft(chatId)

  const restore = (prompt: string) => {
    const rest = typedSince().trim()
    writeDraft(chatId, rest ? `${prompt}\n\n${rest}` : prompt)
  }

  const send = (raw: string) => {
    const prompt = raw.trim()
    if (!prompt || sending) return
    const refused = refusal(prompt)
    setError(refused ?? '')
    if (refused) return
    editorRef.current?.clear()
    const promoted = promoteDraftThread(paneId, { ...pick, files, text: prompt }, typedSince)
    void promoted.then(
      (accepted) => !accepted && restore(prompt),
      () => restore(prompt),
    )
  }

  const openTerminal = () => {
    if (sending) return
    const prompt = { ...pick, files, presentation: 'terminal' as const, text: '' }
    void promoteDraftThread(paneId, prompt, typedSince)
  }

  return { sending, error, send, openTerminal, ...attachments }
}

const greet = () => newThreadGreeting(new Date(), Math.random)

function useGreeting(isVisible: boolean) {
  const [greeting, setGreeting] = useState(() => (isVisible ? greet() : ''))
  const wasVisible = useRef(isVisible)
  useEffect(() => {
    if (isVisible && !wasVisible.current) setGreeting(greet())
    wasVisible.current = isVisible
  }, [isVisible])
  return greeting
}

function useActivation({ isActive }: Pick<DraftChatPaneProps, 'isActive'>, editorRef: EditorRef) {
  useEffect(() => {
    if (isActive && !IS_MOBILE) editorRef.current?.focus()
  }, [isActive, editorRef])
}

function dismissOnEscape(event: KeyboardEvent, onDismiss: (() => void) | undefined) {
  if (event.key !== 'Escape' || event.defaultPrevented) return
  if (!isImeKey(event.nativeEvent)) onDismiss?.()
}

export function DraftChatPane(props: DraftChatPaneProps) {
  const editorRef = useRef<ChatMarkdownEditorHandle>(null)
  const [hasText, setHasText] = useState(false)
  const [entrance] = useState(props.surface === 'welcome')
  const pick = useDraftPickStore((s) => s[props.chatId]) ?? NO_PICK
  const draft = useDraftPromotion(props, editorRef, pick)
  const greeting = useGreeting(props.isVisible)
  useActivation(props, editorRef)

  return (
    <section
      className="agent-chat agent-chat-pane chat new-thread"
      aria-label="Agent chat"
      data-surface={props.surface}
      data-entrance={entrance || undefined}
      style={props.belowOverlayHeader ? BELOW_OVERLAY_HEADER : undefined}
      onKeyDown={(event) => dismissOnEscape(event, draft.sending ? undefined : props.onDismiss)}
    >
      <div role="group" aria-label="New thread" className="thread-card">
        <DraftDocument
          editorRef={editorRef}
          chatId={props.chatId}
          greeting={greeting}
          onHasText={setHasText}
          draft={draft}
        />
        <DraftBar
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
  editorRef,
  chatId,
  greeting,
  onHasText,
  draft,
}: {
  editorRef: EditorRef
  chatId: string
  greeting: string
  onHasText: Dispatch<SetStateAction<boolean>>
  draft: ReturnType<typeof useDraftPromotion>
}) {
  const handleKeyDown = (event: KeyboardEvent<HTMLDivElement>, readMarkdown: () => string) => {
    if (!isSendKey(event)) return
    event.preventDefault()
    draft.send(readMarkdown())
  }
  return (
    <div className="thread-doc">
      <ChatMarkdownEditor
        ref={editorRef}
        placeholder={greeting}
        ariaLabel="New thread"
        persistAs={chatId}
        autoFocus
        document
        plainTitle
        onShapeChange={(shape) => onHasText(!shape.empty)}
        onKeyDown={handleKeyDown}
        className="blk"
      />
      <DraftAttachments files={draft.files} onRemove={draft.detach} />
    </div>
  )
}

function DraftBar({
  draft,
  hasText,
  onSend,
  ...selection
}: {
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
        <span className="grow" />
        <AttachButton disabled={draft.sending} onChoose={draft.attach} />
        <ComposerActionButton
          idleLabel="Start thread"
          hasText={hasText && !draft.sending}
          working={false}
          canStop={false}
          sending={draft.sending}
          onSend={onSend}
        />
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
        title="Attach"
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
  const provider = providers.find((p) => p.id === pick.provider) ?? providers.find((p) => p.enabled)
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
