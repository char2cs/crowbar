import { createRoot, type Root } from 'react-dom/client'
import { createRef, type ComponentProps, type ReactNode } from 'react'
import { flushSync } from 'react-dom'
import { PlateController } from 'platejs/react'
import { Card } from '@/components/ui/card/card'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { AgentChatView } from '@/features/agent/chat/view/agent-chat-view'
import { ChatDock } from '@/features/agent/chat/dock/chat-dock'
import { DndScope } from '@/features/agent/chat/dock/dnd-scope'
import { DraftAttachments } from '@/features/agent/composer/attach/staged/draft-attachments'
import { ComposerSlashPicker } from '@/features/agent/composer/draft/stash/composer-slash-picker'
import type { ChatMarkdownEditorHandle } from '@/features/agent/composer/plate/editor/chat-markdown-editor-handle'
import { ViewSwitch } from '@/features/agent/controls/view-switch'
import { DraftPicker } from '@/features/agent/pane/draft-picker'
import { DraftChatPane } from '@/features/agent/pane/draft-chat-pane'
import { applyFeedFrame } from '@/features/agent/stores/feed/feed-folds'
import { chatStore } from '@/features/agent/stores/chat-store'
import type { AskItem } from '@/features/agent/stores/item/work/ask-item'
import { createWorkspaceStore } from '@/features/workspace/stores/workspace-store'
import { WorkspaceStoreContext } from '@/features/workspace/stores/registry/workspace-context'
import { AgentTerminalFoot } from '@/features/agent/terminal/agent-terminal-foot'
import { AgentTerminalWaitBanner } from '@/features/agent/terminal/agent-terminal-wait-banner'
import { FirstTurnDivider } from '@/features/agent/transcript/first-turn-divider'
import { useAgentProvidersStore } from '@/features/settings/stores/agent-providers-store'
import { getOrCreateHostRuntime } from '@/features/hosts/host-runtime-registry'
import { projectDTO, putEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import '@/features/agent/styles/agent-chat.css'
import '@/features/agent/styles/terminal-foot.css'

type Composer = ComponentProps<typeof ChatDock>['composer']
type Dock = Partial<Omit<ComponentProps<typeof ChatDock>, 'composer'>> & {
  composer?: Partial<Composer>
  text?: string
}

const AT = '2026-10-01T12:00:00Z'
const LOREM = 'The list keeps its place while rows come in, and nothing jumps under the finger. '
const AWAY = 'away'
const noop = () => undefined

const provider: AgentProvider = {
  id: 'claude',
  displayName: 'Claude',
  icon: '',
  connected: true,
  enabled: true,
  mcpEnabled: false,
  modelSelect: true,
  effortSelect: false,
  compaction: false,
  hasTerminal: true,
  hotswap: true,
  terminalStartHere: true,
  models: ['opus'],
  defaultModel: 'opus',
}

const ask: AskItem = {
  kind: 'ask',
  id: 'ask:k1',
  seq: 1,
  turnId: 'turn-1',
  at: AT,
  scope: '',
  toolTarget: 'bun test',
  choice: {
    id: 'k1',
    turnId: 'turn-1',
    seq: 1,
    kind: 'tool_permission',
    toolName: 'Bash',
    options: [
      { id: 'allow', kind: 'allow', label: 'Allow' },
      { id: 'deny', kind: 'deny', label: 'Deny' },
    ],
    pending: true,
    answerable: true,
    at: AT,
  },
}

const footer = {
  provider,
  providers: [provider],
  model: 'opus',
  effort: '',
  telemetry: null,
  onSelectionChange: noop,
  place: 'Harbour',
  viewSwitch: <ViewSwitch presentation="chat" onSelect={noop} />,
}

const COMMANDS = [
  {
    id: 'review',
    insertText: '/review ',
    description: 'Look over the change',
    kind: 'command' as const,
  },
  {
    id: 'plan',
    insertText: '/plan ',
    description: 'Plan before writing',
    kind: 'command' as const,
  },
]

const picker = <ComposerSlashPicker items={COMMANDS} selected={0} query="/" onSelect={noop} />

const files = (
  <DraftAttachments
    files={[{ path: '/notes.txt', name: 'notes.txt' }]}
    note="Waiting"
    onRemove={noop}
  />
)
const waits = <AgentTerminalWaitBanner kind="trust" providerLabel="Claude" onOpenTerminal={noop} />

const DOCKS: Record<string, Dock> = {
  'one line': {},
  'several lines': { text: LOREM.repeat(3) },
  'four lines': { text: LOREM.repeat(2).slice(0, 110) },
  'a list': { pickers: picker },
  'a file': { waiting: files },
  offline: { composer: { offline: true } },
  'a note': { note: 'No agent is installed.', error: 'The file is too large.' },
  signpost: { composer: { live: false, feedError: 'This thread cannot be reached.' } },
  'a request': { composer: { asks: [ask] } },
  'a terminal that waits': {
    composer: { banner: waits, live: false, feedError: 'The terminal waits.' },
  },
}

function ledger(chatId: string) {
  let seq = 0
  return (kind: string, body: object, extra: object = {}) => {
    seq += 1
    const row = { chatId, seq, kind, at: AT, body, ...extra }
    applyFeedFrame(chatId, { type: 'row', row } as Parameters<typeof applyFeedFrame>[1])
  }
}

function seed(chatId: string, isHeld: boolean) {
  const row = ledger(chatId)
  const turn = { turnId: 'turn-1' }
  row('turn_started', { provider: 'claude' }, turn)
  row(
    'subagent',
    { phase: 'start', type: 'Explore', title: 'Find the owner' },
    {
      ...turn,
      scope: 'sub-1',
    },
  )
  row('shell', { phase: 'start', shellId: 's1', kind: 'shell', command: 'bun run dev' }, turn)
  row('prompt_queued', { requestId: 'q1', text: 'and then the tests' })
  if (isHeld) row('queue', { phase: 'held', reason: 'stopped' })
  applyFeedFrame(chatId, { type: 'ready', epoch: 'page' })
}

const plan = [
  { id: '1', text: 'Read the rule', status: 'done' },
  { id: '2', text: 'Move it to its owner', status: 'active' },
] as ComponentProps<typeof ChatDock>['plan']

function composer(text: string | undefined, over: Partial<Composer>): Composer {
  const editorRef = createRef<ChatMarkdownEditorHandle>()
  if (text) setTimeout(() => editorRef.current?.setMarkdown(text))
  return {
    asks: [],
    providerLabel: 'Claude',
    live: true,
    working: false,
    compacting: false,
    sending: false,
    submitUnavailable: false,
    canStop: false,
    focused: false,
    greeting: 'What needs doing?',
    editorRef,
    slashOpen: false,
    onShapeChange: noop,
    onKeyDown: noop,
    onSend: noop,
    onStop: noop,
    onMentionThread: noop,
    onOpenTerminal: noop,
    ...over,
  }
}

function Page({ children }: { children: ReactNode }) {
  return (
    <div
      className="agent-chat-pane chat"
      data-touch
      style={{ position: 'relative', height: '100%' }}
    >
      <div className="agent-chat chat" style={{ position: 'absolute', inset: 0 }}>
        <Card role="note" aria-label="A card of the transcript">
          {LOREM}
        </Card>
        <p>{LOREM.repeat(9)}</p>
        {children}
      </div>
    </div>
  )
}

function DockOf({ name, dock, blank = false }: { name: string; dock: Dock; blank?: boolean }) {
  const { composer: over = {}, text, ...rest } = dock
  return (
    <DndScope>
      <ChatDock
        wsId="w1"
        chatId={name}
        blank={blank}
        dockRef={null}
        plan={plan}
        providers={[provider]}
        failureActions={{} as ComponentProps<typeof ChatDock>['failureActions']}
        onEditQueued={noop}
        pickers={null}
        error=""
        composer={composer(text, over)}
        footer={footer}
        {...rest}
      />
    </DndScope>
  )
}

function NewThread() {
  return (
    <PlateController>
      <DraftChatPane
        paneId="p1"
        chatId="draft-1"
        wsId="w1"
        hostId={AWAY}
        isActive={false}
        isVisible
        surface="modal"
        belowOverlayHeader={false}
      />
    </PlateController>
  )
}

function NewThreadList() {
  const place = { mention: { open: false } } as ComponentProps<typeof DraftPicker>['place']
  const list = { picker: { open: true, items: COMMANDS }, selected: 0, query: '/', pick: noop }
  return (
    <section className="agent-chat agent-chat-pane chat new-thread" data-surface="modal">
      <div className="thread-card">
        <div style={{ flex: 1 }} />
        <DraftPicker place={place} commands={list as never} />
      </div>
    </section>
  )
}

const isChat = (name: string) => name.startsWith('chat')

function Chat({ chatId }: { chatId: string }) {
  return (
    <WorkspaceStoreContext.Provider value={createWorkspaceStore('w1')}>
      <PlateController>
        <div className="agent-chat-pane chat" data-touch style={{ height: '100%' }}>
          <AgentChatView
            wsId="w1"
            chatId={chatId}
            providerId="claude"
            provider="claude"
            providers={[provider]}
            model=""
            effort=""
            presentation="chat"
            live
            canSend
            active
            visible
            isActivePane
            splitEnabled={false}
            onOpenTerminal={noop}
            onSelectionChange={noop}
            onSelectPresentation={noop}
          />
        </div>
      </PlateController>
    </WorkspaceStoreContext.Provider>
  )
}

function seedChat(chatId: string) {
  putEntities('space', [projectDTO({ id: 'w1' })])
  const row = ledger(chatId)
  const message = { requestId: 'q1', text: 'and then the tests' }
  const started = { ...message, requestId: 'p1', text: 'fix it', origin: 'crowbar' }
  row('user_message', started)
  row('turn_started', { provider: 'claude', requestId: 'p1' }, { turnId: 'turn-1' })
  if (chatId === 'chat failed') {
    row('turn_ended', { status: 'done' }, { turnId: 'turn-1' })
    row('user_message', { ...message, origin: 'crowbar' })
    row('prompt_settled', { requestId: 'q1', consumed: false, reason: 'lost' })
  }
  if (chatId === 'chat queued' || chatId === 'chat paused') row('prompt_queued', message)
  if (chatId === 'chat paused') row('queue', { phase: 'held', reason: 'stopped' })
  applyFeedFrame(chatId, { type: 'ready', epoch: 'page' })
  const isUnanswered = chatId === 'chat unanswered'
  chatStore.setState({ unanswered: { [chatId]: isUnanswered ? [{ ...message, wsId: 'w1' }] : [] } })
}

function shape(name: string, slot: HTMLElement): ReactNode {
  if (name === 'new thread') return <NewThread />
  if (name === 'new thread list') return <NewThreadList />
  if (isChat(name)) return <Chat chatId={name} />
  if (name === 'wave') return <FirstTurnDivider />
  if (name === 'document') return <Page>{<DockOf name={name} dock={{}} blank />}</Page>
  if (name === 'terminal') return <AgentTerminalFoot chatId={name} slot={slot} footer={footer} />
  return <Page>{<DockOf name={name} dock={DOCKS[name] ?? {}} />}</Page>
}

let root: Root | undefined

export const SHAPES = [
  ...Object.keys(DOCKS),
  'queue paused',
  'refused',
  'document',
  'new thread',
  'new thread list',
  'terminal',
]

export function showShape(name: string): void {
  root?.unmount()
  useAgentProvidersStore.setState({
    status: 'ready',
    providers: [provider],
    remote: { [AWAY]: [provider] },
  })
  if (isChat(name)) seedChat(name)
  else seed(name, name === 'queue paused')
  getOrCreateHostRuntime(AWAY).getState().setStatus('down')
  const refused = { failure: { kind: 'failed', message: 'The agent refused it.' } }
  if (name === 'refused') chatStore.setState({ refused: { [name]: refused } } as never)
  const host = document.getElementById('dock-page') ?? document.createElement('div')
  host.id = 'dock-page'
  host.className = 'chat-pane-host'
  host.style.cssText =
    'position:fixed;inset:0 auto auto 0;width:390px;height:var(--visible-height, 640px);z-index:9999'
  document.body.append(host)
  root = createRoot(host)
  flushSync(() => root?.render(shape(name, host)))
}
