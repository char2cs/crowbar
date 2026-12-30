import { StrictMode, useEffect, useRef } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { MotionConfig } from 'framer-motion'
import { useStore } from 'zustand'
import { ErrorBoundary } from '@/components/error-boundary'
import { TooltipProvider } from '@/components/ui/tooltip/tooltip-provider'
import { PrimitiveDialogProvider } from '@/components/ui/dialog-host/primitive-dialog-provider'
import { isDraftChatId } from '@/features/agent/lib/chat/draft-chat'
import { IconLoader } from '@/features/extension-page/extension-icon'
import { followFlowFeed } from '@/features/agent/composer/flow/flow-feed'
import { readDraft, writeDraft } from '@/features/agent/composer/draft/persist/draft-persistence'
import { ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import { initialViewState } from '@/features/panes/lib/view/view-state'
import { fillPane } from '@/features/panes/lib/view/view-ops'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { LifecycleMessage } from '@/sdk/pane/lifecycle-message'
import type { PaneClient } from '@/sdk/pane/pane-client'
import type { PaneParams } from '@/sdk/pane/pane-params'
import { ThreadNoticesProvider } from '@/features/agent/transcript/rows/thread-notices-provider'
import { ChatPaneHost } from './chat-pane-host'
import { chatSession, type ChatSession } from './chat-session'
import { draftOf } from '../document/draft-target'
import { followSlotFeed } from '@/features/agent/composer/slot/slot-feed'
import { followFooterFeed } from '@/features/agent/composer/new-thread-footer/feed/footer-feed'
import { FontStyleInjector } from '@/features/settings/components/font-style-injector'

const ACTIVATE = 'activate'

const loadIcon = (name: string) =>
  import('./phosphor-set').then(({ loadPhosphorIcon }) => loadPhosphorIcon(name))

export class ChatPaneMount {
  private root: Root | null = null
  private stopFooter: (() => void) | null = null
  private stopFlow: (() => void) | null = null
  private stopSlots: (() => void) | null = null

  constructor(
    private readonly container: HTMLElement,
    private readonly client: PaneClient,
  ) {}

  start(): void {
    this.client.onLifecycle((message) => this.handle(message))
    windowPaneStore.subscribe((state) => this.follow(state.panes[ROOT_PANE_ID]?.chatId ?? null))
  }

  private follow(chatId: string | null): void {
    const shown = chatSession.getState().chatId
    const repointed = !!chatId && !!shown && chatId !== shown
    if (!repointed) return
    chatSession.setState({ chatId })
  }

  private handle({ event, params, state }: LifecycleMessage): void {
    if (event === 'mount') this.mount(params)
    if (event === ACTIVATE || event === 'deactivate') this.show(params, event)
    if (event === 'park' || event === 'destroy') return this.unmount()
    this.fill(params.threadId ?? '', state)
  }

  private show(params: PaneParams, event: typeof ACTIVATE | 'deactivate'): void {
    chatSession.setState({ active: event === ACTIVATE, ...composerOf(params) })
    if (params.threadId) holdTarget(params.threadId, params)
  }

  private fill(chatId: string, state: unknown): void {
    const text = filledTextOf(state)
    const nothingToFill = !text || !isDraftChatId(chatId)
    if (nothingToFill) return
    addToDraft(chatId, text)
    this.client.setState(null)
  }

  private mount(params: PaneParams): void {
    const chatId = params.threadId
    if (!chatId) throw new Error('the chat pane was opened without a threadId')
    chatSession.setState({
      chatId,
      active: false,
      ...composerOf(params),
    })
    this.stopFooter ??= followFooterFeed(this.client)
    this.stopFlow ??= followFlowFeed(this.client)
    this.stopSlots ??= followSlotFeed(this.client)
    seedPane(chatId, params.spaceId)
    holdTarget(chatId, params)
    this.render()
  }

  private render(): void {
    this.root ??= createRoot(this.container)
    this.root.render(
      <StrictMode>
        <FontStyleInjector />
        <AnnounceChat client={this.client} />
        <MotionConfig reducedMotion="user">
          <TooltipProvider>
            <PrimitiveDialogProvider>
              <ErrorBoundary>
                <IconLoader value={loadIcon}>
                  <ThreadNoticesProvider client={this.client}>
                    <ChatPaneHost client={this.client} />
                  </ThreadNoticesProvider>
                </IconLoader>
              </ErrorBoundary>
            </PrimitiveDialogProvider>
          </TooltipProvider>
        </MotionConfig>
      </StrictMode>,
    )
  }

  private unmount(): void {
    this.root?.unmount()
    this.root = null
    this.stopFooter?.()
    this.stopFooter = null
    this.stopFlow?.()
    this.stopFlow = null
    this.stopSlots?.()
    this.stopSlots = null
    chatSession.setState(chatSession.getInitialState())
  }
}

function filledTextOf(state: unknown): string {
  const text = (state as { text?: unknown } | null)?.text
  return typeof text === 'string' ? text : ''
}

function addToDraft(chatId: string, text: string): void {
  const held = readDraft(chatId)
  const alreadyThere = held === text || held.endsWith(`\n\n${text}`)
  if (alreadyThere) return
  writeDraft(chatId, held ? `${held}\n\n${text}` : text)
}

function composerOf({ surface, awaiting }: PaneParams): Pick<ChatSession, 'surface' | 'awaiting'> {
  const shown = surface === 'modal' || surface === 'welcome' ? surface : 'pane'
  return { surface: shown, awaiting: !!awaiting }
}

function seedPane(chatId: string, spaceId?: string): void {
  windowPaneStore.setState((state) => {
    Object.assign(state, initialViewState())
    fillPane(state, ROOT_PANE_ID, { chatId, runnerId: null, projectId: '', workspaceId: spaceId })
    return state
  })
}

function holdTarget(chatId: string, params: PaneParams): void {
  if (!isDraftChatId(chatId)) return
  windowPaneStore.getState().paneActions.holdDraftTarget(chatId, draftOf(params))
}

function AnnounceChat({ client }: { client: Pick<PaneClient, 'setParams'> }) {
  const chatId = useStore(chatSession, (state) => state.chatId)
  const announced = useRef(chatId)
  useEffect(() => {
    if (!chatId || chatId === announced.current) return
    announced.current = chatId
    const placement = windowPaneStore.getState().panes[ROOT_PANE_ID]?.placement
    client.setParams({ threadId: chatId, ...(placement && { placement }) })
  }, [client, chatId])
  return null
}
