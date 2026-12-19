import { useEffect, useEffectEvent, useLayoutEffect, useRef, useState, type RefObject } from 'react'
<<<<<<< HEAD:app/panes/src/features/agent/components/use-terminal-escort.ts
import { switchToNative, switchToTerminal } from '@/features/agent/api/chat/agent-chat-commands'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { toastSpawnFailure } from '@/features/agent/lib/chat/spawn-error'
import type { ChatPresentation } from '@/features/settings/lib/chat/chat-presentation'
import type { LandingChatPresentation } from '@/features/settings/lib/chat/landing-chat-presentation'
import { IS_MOBILE } from '@/lib/bridge/platform'
=======
import { switchToNative, switchToTerminal } from '@/features/agent/api/chat/agent-chat-commands'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { toastSpawnFailure } from '@/features/agent/lib/chat/spawn-error'
import type { ChatPresentation } from '@/features/settings/lib/chat/chat-presentation'
import type { LandingChatPresentation } from '@/features/settings/lib/chat/landing-chat-presentation'
import { IS_MOBILE } from '@/lib/bridge/platform'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/components/terminal/use-terminal-escort.ts

interface EscortOptions {
  wsId: string
  chatId: string
  providers: AgentProvider[]
  activeProviderId: string
  onTerminalSurface: boolean
  recordedSurface: LandingChatPresentation | null
  waiting: boolean
  isVisible: boolean
  presentation: ChatPresentation
  setPresentation: (next: ChatPresentation) => void
  splitting: boolean
  setSplitFocus: (focus: 'chat' | 'terminal') => void
  setReturnOffered: (offered: boolean) => void
  terminalApiRef: RefObject<{ focus: () => void } | null>
  dormant: boolean
  offline: boolean
  startSession: () => void
}

export function isHotswap(providers: AgentProvider[], providerId: string) {
  const provider = providers.find((candidate) => candidate.id === providerId)
  return { provider, hotswap: provider ? provider.hotswap === true : true }
}

const NONE = 'none'
const SENT = 'sent'
const TERMINAL = 'terminal'
const CHAT = 'chat'

type EscortMark = typeof NONE | typeof SENT

interface EscortContext {
  options: EscortOptions
  escortRef: { current: EscortMark }
}

function showHotswap(options: EscortOptions, next: ChatPresentation): Promise<void> {
  options.setPresentation(next)
  const { wsId, chatId } = options
  const record = next === TERMINAL ? switchToTerminal(wsId, chatId) : switchToNative(wsId, chatId)
  return record.then(
    () => undefined,
    (err: unknown) => console.warn('crowbar: record the chat surface', err),
  )
}

async function enterTerminal(ctx: EscortContext, providerIdOverride?: string): Promise<boolean> {
  const { options } = ctx
  const providerId = providerIdOverride ?? options.activeProviderId
  const { provider, hotswap } = isHotswap(options.providers, providerId)
  if (hotswap) {
    await showHotswap(options, TERMINAL)
    return true
  }
  if (options.onTerminalSurface) {
    options.setPresentation(TERMINAL)
    return true
  }
  if (options.offline) return false
  try {
    await switchToTerminal(options.wsId, options.chatId)
    options.setPresentation(TERMINAL)
    return true
  } catch (err: unknown) {
    toastSpawnFailure(err, provider?.displayName ?? providerId, 'open the terminal view for')
    return false
  }
}

async function leaveToNative(options: EscortOptions, next: ChatPresentation) {
  try {
    await switchToNative(options.wsId, options.chatId)
    options.setPresentation(next)
  } catch (err: unknown) {
    const { provider } = isHotswap(options.providers, options.activeProviderId)
    toastSpawnFailure(err, provider?.displayName ?? options.activeProviderId, 'switch back to')
  }
}

function leaveTerminal(options: EscortOptions, next: ChatPresentation) {
  if (isHotswap(options.providers, options.activeProviderId).hotswap) {
    void showHotswap(options, next)
    return
  }
  void leaveToNative(options, next)
}

function chooseSurface(ctx: EscortContext, next: ChatPresentation) {
  const { options, escortRef } = ctx
  const { presentation, setPresentation } = options
  escortRef.current = NONE
  if (next !== TERMINAL) options.setReturnOffered(false)
  if (next === 'split') options.setSplitFocus(presentation === TERMINAL ? TERMINAL : CHAT)
  if (next === presentation) {
    setPresentation(next)
    return
  }
  if (isHotswap(options.providers, options.activeProviderId).hotswap) {
    void showHotswap(options, next)
    return
  }
  if (next === TERMINAL) {
    void enterTerminal(ctx)
    return
  }
  if (presentation !== TERMINAL) {
    setPresentation(next)
    return
  }
  leaveTerminal(options, next)
}

function focusSplitTerminal(options: EscortOptions) {
  options.setSplitFocus(TERMINAL)
  options.terminalApiRef.current?.focus()
}

function openTerminal(ctx: EscortContext) {
  const { options } = ctx
  const { dormant, startSession } = options
  if (options.splitting) {
    focusSplitTerminal(options)
    if (dormant) startSession()
    return
  }
  void enterTerminal(ctx).then((entered) => {
    if (entered && dormant) startSession()
  })
}

function openTerminalFromBanner(ctx: EscortContext) {
  if (ctx.options.splitting) {
    focusSplitTerminal(ctx.options)
    return
  }
  ctx.escortRef.current = SENT
  void enterTerminal(ctx)
}

function escortHandlers(ctx: EscortContext) {
  return {
    enterTerminal: (providerId?: string) => enterTerminal(ctx, providerId),
    chooseSurface: (next: ChatPresentation) => chooseSurface(ctx, next),
    openTerminal: () => openTerminal(ctx),
    openTerminalFromBanner: () => openTerminalFromBanner(ctx),
  }
}

function usePhoneRecall(options: EscortOptions) {
  const recordedKnown = options.recordedSurface !== null
  const takeChatOnPhone = useEffectEvent(() => {
    const recalled =
      IS_MOBILE &&
      options.isVisible &&
      options.recordedSurface === TERMINAL &&
      options.presentation !== TERMINAL
    if (recalled) void showHotswap(options, CHAT)
  })
  useEffect(() => {
    takeChatOnPhone()
  }, [options.chatId, options.isVisible, recordedKnown])
}

function settleReturnOffer(options: EscortOptions, escortRef: EscortContext['escortRef']) {
  if (options.waiting) return
  const sent = escortRef.current === SENT
  escortRef.current = NONE
  options.setReturnOffered(sent && options.presentation === TERMINAL)
}

function useReturnOffer(options: EscortOptions, escortRef: EscortContext['escortRef']) {
  const onWaitEdge = useEffectEvent(() => settleReturnOffer(options, escortRef))
  useEffect(() => {
    onWaitEdge()
  }, [options.waiting])
}

export function useTerminalEscort(options: EscortOptions) {
  const escortRef = useRef<EscortMark>(NONE)
  usePhoneRecall(options)
  useReturnOffer(options, escortRef)
  const [latest] = useState(() => ({ current: escortHandlers({ options, escortRef }) }))
  useLayoutEffect(() => {
    latest.current = escortHandlers({ options, escortRef })
  })
  const [handlers] = useState(() => ({
    enterTerminal: (providerId?: string) => latest.current.enterTerminal(providerId),
    chooseSurface: (next: ChatPresentation) => latest.current.chooseSurface(next),
    openTerminal: () => latest.current.openTerminal(),
    openTerminalFromBanner: () => latest.current.openTerminalFromBanner(),
  }))
  return handlers
}
