import { memo } from 'react'
import { ArrowCounterClockwiseIcon } from '@phosphor-icons/react'
import { Button } from '@/components/ui/button/button'
import { keepFocus } from '@/lib/interaction/keep-focus'
import { cn } from '@/lib/styling/class-names'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { PencilIcon } from '@/features/agent/agent-icons'
import { useChatStore } from '@/features/agent/stores/chat-store'
import type { UserItem } from '@/features/agent/stores/item/dialogue/user-item'
import { MarkdownMessageStatic } from '@/features/agent/transcript/plate/message/markdown-message-static'
import { MessageBoundary } from '@/features/agent/transcript/rows/message-boundary'
import { slashCommand } from '@/features/agent/transcript/lib/payload/slash-command'
import { ShowFull } from '@/features/agent/transcript/rows/show-full'
import type { PromptActions } from '@/features/agent/transcript/rows/message/prompt-actions'

const REFUSED = 'refused'
const PENDING = 'pending'
const HARNESS = 'harness'
const MAX_INLINE_CHARS = 160
const MAX_INLINE_LINES = 3
const SESSION_LOST_TEXT = 'The session was lost. Start a new conversation to send this.'

type Unsent = 'sending' | typeof PENDING | typeof REFUSED

interface PromptState {
  text?: string
  state?: Unsent
  error?: string
  retried?: boolean
  builtin?: boolean
  partial?: boolean
}

function refusedWords(reason: string) {
  if (reason === 'not_started') return undefined
  if (reason === 'session_lost') return SESSION_LOST_TEXT
  if (reason === 'stopped') return 'Stopped before it was answered. Retry sends it again.'
  return 'The provider never took this prompt. Retry sends it again.'
}

function usePromptState(chatId: string, id: string, item?: UserItem): PromptState {
  const requestId = item ? item.requestId : id.slice(2)
  const unsent = useChatStore((s) =>
    item ? undefined : s.sending[chatId]?.find((entry) => entry.requestId === requestId),
  )
  const fact = useChatStore((s) =>
    requestId && item?.origin === 'crowbar' ? s.feeds[chatId]?.facts.prompts[requestId] : undefined,
  )
  const retried = useChatStore((s) => {
    const queue = s.feeds[chatId]?.facts.queue ?? []
    const waiting = [...(s.sending[chatId] ?? []), ...(s.unanswered[chatId] ?? []), ...queue]
    return item !== undefined && waiting.some((entry) => entry.retryOf === requestId)
  })
  if (unsent) return { text: unsent.text, state: 'sending' }
  if (fact?.state === PENDING) return { text: item?.text, state: PENDING }
  if (fact?.state === 'settled' && fact.builtin) return { text: item?.text, builtin: true }
  if (fact?.state !== REFUSED) return { text: item?.text }
  const error = refusedWords(fact.reason)
  const partial = item?.fullSeq !== undefined
  return { text: item?.text, state: REFUSED, error, retried, partial }
}

function MachineRow({ chatId, item, name }: { chatId: string; item: UserItem; name: string }) {
  const harness = item.origin === HARNESS
  const big = item.text.length > MAX_INLINE_CHARS || item.text.split('\n').length > MAX_INLINE_LINES
  return (
    <article className="row" data-row-id={item.id} data-role={harness ? HARNESS : 'notice'}>
      <div
        className={harness ? HARNESS : 'notice'}
        role={harness ? undefined : 'alert'}
        data-selectable
      >
        {harness && (
          <p className="meta" data-testid="message-harness-label">
            Sent to the agent by {name} — not by you
          </p>
        )}
        {!harness ? (
          <span>{item.text}</span>
        ) : big ? (
          <details>
            <summary>Show payload</summary>
            <pre>
              <code>{item.text}</code>
            </pre>
          </details>
        ) : (
          <code>{item.text}</code>
        )}
        <ShowFull chatId={chatId} id={item.id} fullSeq={item.fullSeq} what="message" />
      </div>
    </article>
  )
}

function SlashRow({
  id,
  command,
  args,
  builtin,
}: {
  id: string
  command: string
  args: string
  builtin?: boolean
}) {
  return (
    <article className="row slash-row" data-row-id={id} data-role="user">
      <span className="slash-marker" data-testid="slash-command">
        {command}
      </span>
      {args && <span className="slash-args">{args}</span>}
      {builtin && <span className="slash-args">Ran in the terminal</span>}
    </article>
  )
}

function PromptActs({
  requestId,
  text,
  state,
  retried,
  actions,
}: {
  requestId: string
  text: string
  state: Unsent
  retried?: boolean
  actions: PromptActions
}) {
  if (state !== REFUSED) return null
  return (
    <span className="acts">
      {!retried && (
        <Button
          size="icon-sm"
          variant="ghost"
          tooltip="Retry"
          aria-label="Retry prompt"
          onMouseDown={keepFocus}
          onClick={() => actions.retry(requestId)}
        >
          <ArrowCounterClockwiseIcon />
        </Button>
      )}
      <Button
        size="icon-sm"
        variant="ghost"
        tooltip="Edit"
        aria-label="Edit prompt"
        onMouseDown={keepFocus}
        onClick={() => actions.edit(requestId, text)}
      >
        <PencilIcon />
      </Button>
    </span>
  )
}

const isMachineOrigin = (item: UserItem) => item.origin === HARNESS || item.origin === 'note'

interface PromptView {
  id: string
  text: string
  state: Unsent
  firstTurn: boolean
  error?: string
  retried?: boolean
  partial?: boolean
  actions: PromptActions
}

function QueuedPrompt(props: PromptView) {
  const { id, text, state, firstTurn, error, retried, partial, actions } = props
  const bad = state === REFUSED
  return (
    <div className={firstTurn ? 'frozen firstq' : cn('queued', bad ? 'bad' : 'sent')}>
      <MarkdownMessageStatic variant="chat" className={firstTurn ? undefined : 'txt'}>
        {text}
      </MarkdownMessageStatic>
      {error && (
        <span className="err" data-selectable>
          {error}
        </span>
      )}
      {!partial && (
        <PromptActs
          requestId={id.slice(2)}
          text={text}
          state={state}
          retried={retried}
          actions={actions}
        />
      )}
    </div>
  )
}

function SentPrompt({ text, firstTurn }: { text: string; firstTurn: boolean }) {
  return (
    <div className={firstTurn ? 'frozen' : 'bubble'}>
      <MessageBoundary text={text}>
        <MarkdownMessageStatic diagrams variant="chat" className="break-words">
          {text}
        </MarkdownMessageStatic>
      </MessageBoundary>
    </div>
  )
}

function UserRowBody({
  chatId,
  id,
  item,
  providers,
  provider,
  firstTurn,
  actions,
}: {
  chatId: string
  id: string
  item?: UserItem
  providers: AgentProvider[]
  provider?: string
  firstTurn: boolean
  actions: PromptActions
}) {
  const { text, state, error, retried, partial, builtin } = usePromptState(chatId, id, item)
  if (item && isMachineOrigin(item)) {
    const name = providers.find((p) => p.id === provider)?.displayName ?? provider ?? 'the provider'
    return <MachineRow chatId={chatId} item={item} name={name} />
  }
  if (text === undefined) return null
  const slash = state ? undefined : slashCommand(text)
  if (slash) return <SlashRow id={id} command={slash.command} args={slash.args} builtin={builtin} />
  return (
    <article
      className={cn('row stacked', !firstTurn && 'me')}
      data-row-id={id}
      data-role="user"
      data-state={state}
      data-testid={state ? 'queued-prompt' : undefined}
      data-first-turn={firstTurn ? 'true' : undefined}
    >
      {state ? (
        <QueuedPrompt
          id={id}
          text={text}
          state={state}
          firstTurn={firstTurn}
          error={error}
          retried={retried}
          partial={partial}
          actions={actions}
        />
      ) : (
        <SentPrompt text={text} firstTurn={firstTurn} />
      )}
      <ShowFull chatId={chatId} id={id} fullSeq={item?.fullSeq} what="message" />
      {builtin && <p className="meta">Ran in the terminal</p>}
    </article>
  )
}

export const UserRow = memo(UserRowBody)
