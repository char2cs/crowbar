import { useEffect, useRef, useState } from 'react'
import { useStore } from 'zustand'
<<<<<<< HEAD:app/panes/src/features/agent/components/use-pane-state.ts
import { selectRunnerChat, useSelect } from '@/core/entities/selection/select'
import { isBlankChat, useComposerFacts } from '@/features/agent/chat/draft/use-composer-facts'
import type { AgentChatPaneBodyProps } from '@/features/agent/components/pane/agent-chat-pane-body-props'
=======
import { selectRunnerChat, useSelect } from '@/core/entities/selection/select'
import { isBlankChat, useComposerFacts } from '@/features/agent/chat/draft/use-composer-facts'
import type { AgentChatPaneBodyProps } from '@/features/agent/components/pane/agent-chat-pane-body-props'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/components/state/use-pane-state.ts
import {
  ATTACHED,
  CHAT_VIEW,
  REVIVING,
  TERMINAL_VIEW,
} from '@/features/agent/components/state/pane-views'
import { isHotswap } from '@/features/agent/components/terminal/use-terminal-escort'
import { usePaneAttachment } from '@/features/agent/components/state/use-pane-attachment'
import { useChatField } from '@/features/agent/hooks/chat/use-chat-entity'
import { useChatListReady } from '@/features/agent/hooks/chat/use-chat-providers'
import {
  useChatPresentation,
  useTerminalGridSlack,
} from '@/features/agent/hooks/chat/use-chat-presentation'
import { usePaneProviders } from '@/features/agent/hooks/pane/use-pane-providers'
import { holdForTerminal } from '@/features/agent/stores/outbox/chat-outbox'
import { useChatStore } from '@/features/agent/stores/chat-store'
<<<<<<< HEAD:app/panes/src/features/agent/components/use-pane-state.ts
import { deliveryPending as promptOnItsWay } from '@/features/agent/stores/outbox/outbox'
import { isChatRecalled } from '@/features/hosts/lib/placement/host-resolve-cached'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { useZoomStore } from '@/features/window/stores/layout/zoom-store'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { ChatPresentation } from '@/features/settings/lib/chat/chat-presentation'
import type { LandingChatPresentation } from '@/features/settings/lib/chat/landing-chat-presentation'
import type { TerminalFocusHandle } from '@/features/terminal/components/connection/terminal-focus-handle'
=======
import { deliveryPending as promptOnItsWay } from '@/features/agent/stores/outbox/outbox'
import { isChatRecalled } from '@/features/hosts/lib/placement/host-resolve-cached'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { useZoomStore } from '@/features/window/stores/layout/zoom-store'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { ChatPresentation } from '@/features/settings/lib/chat/chat-presentation'
import type { LandingChatPresentation } from '@/features/settings/lib/chat/landing-chat-presentation'
import type { TerminalFocusHandle } from '@/features/terminal/components/connection/terminal-focus-handle'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/components/state/use-pane-state.ts

function usePaneOpened({ isVisible }: AgentChatPaneBodyProps): boolean {
  const [opened, setOpened] = useState(isVisible)
  if (isVisible && !opened) setOpened(true)
  return opened
}

function useShownChatId(runnerId: string, chatId: string): string {
  const runnerChatId = useSelect((s) => (runnerId ? selectRunnerChat(s, runnerId) : ''))
  return runnerChatId || chatId
}

type PaneFields = ReturnType<typeof usePaneChatFields>

function usePaneChatFields(chatId: string) {
  return {
    activeProviderId: useChatField(chatId, (c) => c?.activeProviderId ?? ''),
    onTerminalSurface: useChatField(chatId, (c) => c?.surface === TERMINAL_VIEW),
    working: useChatField(chatId, (c) => c?.working ?? false),
    chatModel: useChatField(chatId, (c) => c?.model ?? ''),
    chatEffort: useChatField(chatId, (c) => c?.effort ?? ''),
    launchModel: useChatField(chatId, (c) => c?.launchModel ?? ''),
    waitKind: useChatField(chatId, (c) => c?.terminalWait?.kind),
    waitAnswers: useChatField(chatId, (c) => c?.terminalWait?.answers),
  }
}

function usePaneSurfaces(chatId: string, hostId: string, fields: PaneFields) {
  const providers = usePaneProviders(hostId)
  const hotswap = isHotswap(providers, fields.activeProviderId).hotswap
  const recordedSurface = useChatField(chatId, (c) => (hotswap ? (c?.surface ?? null) : null))
  const heldView: LandingChatPresentation = fields.onTerminalSurface ? TERMINAL_VIEW : CHAT_VIEW
  const heldSurface = hotswap ? null : heldView
  return { providers, recordedSurface, heldSurface }
}

function usePanePresentation(chatId: string, surfaces: ReturnType<typeof usePaneSurfaces>) {
  const splitContainerRef = useRef<HTMLDivElement>(null)
  const presentation = useChatPresentation(
    chatId,
    splitContainerRef,
    surfaces.heldSurface,
    surfaces.recordedSurface,
  )
  const terminalOnly = presentation.presentation === TERMINAL_VIEW && !presentation.splitting
  useEffect(() => (terminalOnly ? holdForTerminal(chatId) : undefined), [terminalOnly, chatId])
  return { ...presentation, splitContainerRef }
}

function usePaneOutbox(chatId: string) {
  const queuedPromptCount = useChatStore((s) => s.outbox[chatId]?.length ?? 0)
  const cancelablePromptCount = useChatStore(
    (s) => s.outbox[chatId]?.filter((item) => item.state !== 'sending').length ?? 0,
  )
  const deliveryPending = useChatStore((s) =>
    promptOnItsWay(s.outbox[chatId], s.feeds[chatId]?.facts),
  )
  return { queuedPromptCount, cancelablePromptCount, deliveryPending }
}

function usePaneRefs() {
  return {
    root: useRef<HTMLDivElement>(null),
    column: useRef<HTMLDivElement>(null),
    chatSurface: useRef<HTMLDivElement>(null),
    terminalSurface: useRef<HTMLDivElement>(null),
    terminalApi: useRef<TerminalFocusHandle | null>(null),
  }
}

function useRunnerSync(props: AgentChatPaneBodyProps, shownChatId: string, attach: PaneAttach) {
  const { paneId, chatId, runnerId } = props
  const { known, liveRunnerId } = attach
  useEffect(() => {
    if (!known || shownChatId !== chatId) return
    if (liveRunnerId === runnerId) return
    windowPaneStore.getState().paneActions.setPaneRunner(paneId, liveRunnerId || null)
  }, [paneId, known, chatId, runnerId, shownChatId, liveRunnerId])
}

type PaneAttach = ReturnType<typeof usePaneAttachment>

function usePaneViewVisible(props: AgentChatPaneBodyProps, attach: PaneAttach): boolean {
  const listSeeded = useChatListReady()
  const recorded = useStore(windowPaneStore, (s) => s.panes[props.paneId]?.workspaceId != null)
  const placed = recorded || isChatRecalled(props.chatId)
  return props.isVisible && (attach.known || (!listSeeded && placed))
}

interface BannerInputs {
  blank: boolean
  waiting: boolean
  presentation: string
  attachmentState: string
  deliveryPending: boolean
}

function bannerFlags({
  blank,
  waiting,
  presentation,
  attachmentState,
  deliveryPending,
}: BannerInputs) {
  const chatSide = presentation !== TERMINAL_VIEW
  const reviving = attachmentState === REVIVING && !deliveryPending
  return {
    waitingBannerShown: waiting && blank,
    revivingBannerShown: chatSide && blank && reviving,
  }
}

function usePaneAttach(
  props: AgentChatPaneBodyProps,
  shownChatId: string,
  state: {
    fields: PaneFields
    providers: AgentProvider[]
    presentation: ChatPresentation
    deliveryPending: boolean
  },
) {
  const { providers, fields, presentation, deliveryPending } = state
  const label = providers.find((p) => p.id === fields.activeProviderId)?.displayName
  return usePaneAttachment({
    wsId: props.wsId,
    hostId: props.hostId,
    chatId: shownChatId,
    providerName: label || 'the agent',
    presentation,
    promptReplacing: deliveryPending,
  })
}

export function usePaneState(props: AgentChatPaneBodyProps) {
  const opened = usePaneOpened(props)
  const shownChatId = useShownChatId(props.runnerId, props.chatId)
  const fields = usePaneChatFields(shownChatId)
  const surfaces = usePaneSurfaces(shownChatId, props.hostId, fields)
  const view = usePanePresentation(shownChatId, surfaces)
  const outbox = usePaneOutbox(shownChatId)
  const blank = isBlankChat(useComposerFacts(shownChatId), outbox.queuedPromptCount)
  const { providers } = surfaces
  const { presentation } = view
  const attach = usePaneAttach(props, shownChatId, { fields, providers, presentation, ...outbox })
  useRunnerSync(props, shownChatId, attach)
  const refs = usePaneRefs()
  const attachmentState = attach.attachment.state
  const waiting = fields.waitKind !== undefined
  const deliveryPending = outbox.deliveryPending
  const banners = bannerFlags({ blank, waiting, presentation, attachmentState, deliveryPending })
  const measuring = attachmentState === ATTACHED && presentation === TERMINAL_VIEW
  const gridSlack = useTerminalGridSlack(measuring ? refs.column : null)
  const viewVisible = usePaneViewVisible(props, attach)
  const chatZoom = useZoomStore.use.zoom()
  return {
    opened,
    shownChatId,
    fields,
    waiting,
    ...surfaces,
    view,
    outbox,
    attach,
    refs,
    ...banners,
    gridSlack,
    viewVisible,
    chatZoom,
  }
}
