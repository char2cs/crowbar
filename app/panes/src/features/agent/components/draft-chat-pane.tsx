import {
  useEffect,
  useRef,
  useState,
  type CSSProperties,
  type Dispatch,
  type KeyboardEvent,
  type RefObject,
  type SetStateAction,
} from 'react'
import type { PermissionLevel } from '@/features/agent/api/agent-providers-api'
import { promoteDraftThread } from '@/components/layout/draft-promote'
import { draftOfPane } from '@/components/layout/draft-thread'
import { GhostPrompts } from '@/features/agent/chat/ghost-prompts'
import { isSendKey } from '@/features/agent/chat/lib/send-key'
import { newThreadPhrase } from '@/features/agent/chat/new-thread-phrase'
import { ComposerActionButton } from '@/features/agent/composer/composer-action-button'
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
import { refusal } from '@/features/agent/stores/lib/outbox'
import { CHROME_ROW_HEIGHT_PX } from '@/lib/chrome-metrics'

interface DraftChatPaneProps {
  paneId: string
  chatId: string
  wsId: string
  hostId: string
  isActive: boolean
  surface: ComposerSurface
  belowOverlayHeader: boolean
  onDismiss?: () => void
}

const BELOW_OVERLAY_HEADER = {
  '--agent-header-clearance': `${CHROME_ROW_HEIGHT_PX + 8}px`,
} as CSSProperties

type DraftPick = {
  provider: string
  model: string
  effort: string
  permissionLevel: PermissionLevel | ''
}

const NO_PICK: DraftPick = { provider: '', model: '', effort: '', permissionLevel: '' }

type EditorRef = RefObject<ChatMarkdownEditorHandle | null>

function useDraftPromotion(paneId: string, editorRef: EditorRef, pick: DraftPick) {
  const [sending, setSending] = useState(false)
  const [error, setError] = useState('')
  const typedSince = () => editorRef.current?.getMarkdown() ?? ''

  const restore = (prompt: string, draftId: string | undefined) => {
    setSending(false)
    if (draftOfPane(paneId)?.draftId !== draftId) return
    const rest = typedSince().trim()
    editorRef.current?.setMarkdown(rest ? `${prompt}\n\n${rest}` : prompt)
  }

  const send = (raw: string) => {
    const prompt = raw.trim()
    if (!prompt || sending) return
    const refused = refusal(prompt)
    setError(refused ?? '')
    if (refused) return
    setSending(true)
    const draftId = draftOfPane(paneId)?.draftId
    editorRef.current?.clear()
    const promoted = promoteDraftThread(paneId, { ...pick, text: prompt }, typedSince)
    void promoted.finally(() => restore(prompt, draftId))
  }

  const openTerminal = () => {
    if (sending) return
    setSending(true)
    const prompt = { ...pick, presentation: 'terminal' as const, text: '' }
    void promoteDraftThread(paneId, prompt, typedSince).finally(() => setSending(false))
  }

  return { sending, error, send, openTerminal }
}

function useActivation({ isActive }: Pick<DraftChatPaneProps, 'isActive'>, editorRef: EditorRef) {
  const [phrase, setPhrase] = useState(() => newThreadPhrase(Math.random))
  useEffect(() => {
    if (!isActive) return
    setPhrase(newThreadPhrase(Math.random))
    if (!IS_MOBILE) editorRef.current?.focus()
  }, [isActive, editorRef])
  return phrase
}

function dismissOnEscape(event: KeyboardEvent, onDismiss: (() => void) | undefined) {
  if (event.key === 'Escape' && !event.defaultPrevented) onDismiss?.()
}

export function DraftChatPane(props: DraftChatPaneProps) {
  const editorRef = useRef<ChatMarkdownEditorHandle>(null)
  const [hasText, setHasText] = useState(false)
  const [entrance] = useState(props.surface === 'welcome')
  const [pick, setPick] = useState(NO_PICK)
  const draft = useDraftPromotion(props.paneId, editorRef, pick)
  const phrase = useActivation(props, editorRef)

  return (
    <section
      className="agent-chat agent-chat-pane chat new-thread"
      aria-label="Agent chat"
      data-surface={props.surface}
      data-entrance={entrance || undefined}
      style={props.belowOverlayHeader ? BELOW_OVERLAY_HEADER : undefined}
      onKeyDown={(event) => dismissOnEscape(event, props.onDismiss)}
    >
      <div role="group" aria-label="New thread" className="thread-card">
        <DraftDocument
          editorRef={editorRef}
          chatId={props.chatId}
          phrase={phrase}
          hasText={hasText}
          onHasText={setHasText}
          onSend={draft.send}
        />
        <DraftBar
          wsId={props.wsId}
          hostId={props.hostId}
          pick={pick}
          onPick={setPick}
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
  phrase,
  hasText,
  onHasText,
  onSend,
}: {
  editorRef: EditorRef
  chatId: string
  phrase: string
  hasText: boolean
  onHasText: Dispatch<SetStateAction<boolean>>
  onSend: (markdown: string) => void
}) {
  const handleKeyDown = (event: KeyboardEvent<HTMLDivElement>, readMarkdown: () => string) => {
    if (!isSendKey(event)) return
    event.preventDefault()
    onSend(readMarkdown())
  }
  return (
    <div className="thread-doc">
      <ChatMarkdownEditor
        ref={editorRef}
        placeholder={phrase}
        ariaLabel="New thread"
        persistAs={chatId}
        autoFocus
        document
        onShapeChange={(shape) => onHasText(!shape.empty)}
        onKeyDown={handleKeyDown}
        className="blk"
      />
      {!hasText && <GhostPrompts />}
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
  onPick: Dispatch<SetStateAction<DraftPick>>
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
        <ComposerActionButton
          idleLabel="Start thread"
          hasText={hasText}
          working={false}
          canStop={false}
          sending={draft.sending}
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
  onPick: Dispatch<SetStateAction<DraftPick>>
  sending: boolean
  onOpenTerminal: () => void
}) {
  const providers = usePaneProviders(hostId)
  const provider = providers.find((p) => p.id === pick.provider) ?? providers.find((p) => p.enabled)
  const draft = {
    hostId,
    level: pick.permissionLevel,
    onPick: (permissionLevel: PermissionLevel) => onPick((was) => ({ ...was, permissionLevel })),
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
        onSelectionChange={(next, model, effort) =>
          onPick((was) => ({ ...was, provider: next, model, effort }))
        }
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
