import { StrictMode, useEffect, useRef } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { MotionConfig } from 'framer-motion'
import { useStore } from 'zustand'
import { ErrorBoundary } from '@/components/error-boundary'
import { TooltipProvider } from '@/components/ui/tooltip/tooltip-provider'
import { PrimitiveDialogProvider } from '@/components/ui/dialog-host/primitive-dialog-provider'
import { isDraftChatId } from '@/features/agent/lib/chat/draft-chat'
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
import { closeModelPickers } from '@/features/agent/controls/model/model-picker-open'
import { draftOf } from '../document/draft-target'
import { announced } from './draft/announced'
import { followSlotFeed } from '@/features/agent/composer/slot/slot-feed'
import { forgetFooterValues } from '@/features/agent/composer/new-thread-footer/feed/footer-values'
import { followFooterFeed } from '@/features/agent/composer/new-thread-footer/feed/footer-feed'
import { FontStyleInjector } from '@/features/settings/components/font-style-injector'
import { ToldEmpty } from '@/features/agent/chat/told-empty'
import { WaitingChat } from '@/features/agent/chat/view/waiting-chat'
import { isPhone } from '@/lib/shell/platform'

export class ChatPaneMount {
  private root: Root | null = null
  private asked?: string
  private stopFooter: (() => void) | null = null
  private stopSlots: (() => void) | null = null

  constructor(
    private readonly container: HTMLElement,
    private readonly client: PaneClient,
  ) {}

  start(): void {
    this.client.onLifecycle((message) => this.handle(message))
    windowPaneStore.subscribe((state) => this.follow(state.panes[ROOT_PANE_ID]?.chatId ?? null))
    if (isPhone()) this.render()
  }

  private follow(chatId: string | null): void {
    const shown = chatSession.getState().chatId
    const repointed = !!chatId && !!shown && chatId !== shown
    if (!repointed) return
    chatSession.setState({ chatId })
  }

  private handle({ event, params }: LifecycleMessage): void {
    if (event === 'mount') this.mount(params)
    if (event === 'activate' || event === 'deactivate') this.takeNext(params)
    if (event === 'activate') chatSession.setState({ active: true, ...composerOf(params) })
    if (event === 'deactivate') chatSession.setState({ active: false, ...composerOf(params) })
    if (event === 'park') this.park()
    if (event === 'destroy') this.unmount()
  }

  private mount(params: PaneParams): void {
    const chatId = params.threadId
    if (!chatId) throw new Error('the chat pane was opened without a threadId')
    this.stopFooter ??= followFooterFeed(this.client)
    this.stopSlots ??= followSlotFeed(this.client)
    this.seat(chatId, params)
    this.render()
  }

  private takeNext(params: PaneParams): void {
    const next = params.threadId
    if (!next) return
    if (next !== chatSession.getState().chatId) return this.seat(next, params)
    holdTarget(next, params)
    this.startAnew(next, params.asked)
  }

  private startAnew(chatId: string, asked: string | undefined): void {
    if (!asked || asked === this.asked) return
    this.asked = asked
    forgetFooterValues(chatId)
  }

  private seat(chatId: string, params: PaneParams): void {
    const seat = chatSession.getState().seat + 1
    this.asked = params.asked
    chatSession.setState({ chatId, seat, active: false, ...composerOf(params) })
    closeModelPickers()
    seedPane(chatId, params.spaceId)
    holdTarget(chatId, params)
  }

  private render(): void {
    this.root ??= createRoot(this.container)
    this.root.render(
      <StrictMode>
        <FontStyleInjector />
        <MotionConfig reducedMotion="user">
          <TooltipProvider>
            <ChatSeat client={this.client} />
          </TooltipProvider>
        </MotionConfig>
      </StrictMode>,
    )
  }

  private park(): void {
    if (!isPhone()) return this.unmount()
    const seat = chatSession.getState().seat + 1
    this.letGo(seat)
    windowPaneStore.setState(initialViewState())
  }

  private unmount(): void {
    this.root?.unmount()
    this.root = null
    this.letGo(0)
  }

  private letGo(seat: number): void {
    this.stopFooter?.()
    this.stopFooter = null
    this.stopSlots?.()
    this.stopSlots = null
    chatSession.setState({ ...chatSession.getInitialState(), seat })
  }
}

function ChatSeat({ client }: { client: PaneClient }) {
  const seat = useStore(chatSession, (state) => state.seat)
  return (
    <PrimitiveDialogProvider key={seat}>
      <AnnounceChat client={client} />
      <ErrorBoundary>
        <SeatedChat client={client} />
      </ErrorBoundary>
    </PrimitiveDialogProvider>
  )
}

function SeatedChat({ client }: { client: PaneClient }) {
  const waits = useStore(chatSession, (state) => isPhone() && !state.chatId)
  const empty = useStore(chatSession, (state) => state.empty)
  if (waits) return <WaitingChat />
  return (
    <ToldEmpty.Provider value={empty}>
      <ThreadNoticesProvider client={client}>
        <ChatPaneHost client={client} />
      </ThreadNoticesProvider>
    </ToldEmpty.Provider>
  )
}

type Composer = Pick<ChatSession, 'surface' | 'awaiting' | 'empty'>

function composerOf({ surface, awaiting, empty }: PaneParams): Composer {
  const shown = surface === 'modal' || surface === 'welcome' ? surface : 'pane'
  return { surface: shown, awaiting: !!awaiting, empty: empty ? empty === 'true' : undefined }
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
  const told = useRef(chatId)
  useEffect(() => {
    if (!chatId || chatId === told.current) return
    told.current = chatId
    client.setParams(announced(chatId))
  }, [client, chatId])
  return null
}
