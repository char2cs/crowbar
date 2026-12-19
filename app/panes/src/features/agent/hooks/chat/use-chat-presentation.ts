import { useCallback, useEffect, useRef, useState, type RefObject } from 'react'
import {
  getDefaultChatPresentation,
  useSplitPresentationEnabled,
  type ChatPresentation,
} from '@/features/settings/lib/chat/chat-presentation'
import { type LandingChatPresentation } from '@/features/settings/lib/chat/landing-chat-presentation'
import { chatStore, useChatStore } from '@/features/agent/stores/chat-store'
<<<<<<< HEAD:app/panes/src/features/agent/hooks/use-chat-presentation.ts
import { IS_MOBILE } from '@/lib/bridge/platform'
import type { PaneViewPresentation } from '@/features/agent/hooks/pane/pane-view-presentation'
=======
import { IS_MOBILE } from '@/lib/bridge/platform'
import type { PaneViewPresentation } from '@/features/agent/hooks/pane/pane-view-presentation'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/hooks/chat/use-chat-presentation.ts

const TERMINAL = 'terminal'
const CHAT = 'chat'
const SPLIT = 'split'
const SIDE_BY_SIDE = 'side-by-side'
const TABS = 'tabs'

type Container = { current: HTMLElement | null }

export const SPLIT_MIN_HALF_PX = 340
const SPLIT_SIDE_BY_SIDE_MIN_PX = 780
export const SPLIT_MIN_STACKED_PX = 160
export const SPLIT_DEFAULT_SIZES: [number, number] = [45, 55]

const finiteOrZero = (size: number) => (Number.isFinite(size) ? size : 0)

function measureInto<T>(
  containerRef: Container,
  deriveRef: { current: (width: number, height: number) => T },
  setValue: (value: T) => void,
) {
  const el = containerRef.current
  if (!el) return
  setValue(deriveRef.current(finiteOrZero(el.clientWidth), finiteOrZero(el.clientHeight)))
}

function useSplitMeasure<T>(
  containerRef: Container | null,
  derive: (width: number, height: number) => T,
  initial: T,
): T {
  const deriveRef = useRef(derive)
  deriveRef.current = derive
  const [value, setValue] = useState<T>(initial)

  useEffect(() => {
    const container = containerRef?.current
    if (!containerRef || !container) return
    const measure = () => measureInto(containerRef, deriveRef, setValue)
    const observer = new ResizeObserver(measure)
    observer.observe(container)
    measure()
    return () => observer.disconnect()
  }, [containerRef])

  return value
}

function deriveStacked(width: number): boolean {
  return width > 0 && width < SPLIT_SIDE_BY_SIDE_MIN_PX
}

function rememberChosen(chatId: string, presentation: ChatPresentation): void {
  chatStore.setState((s) => ({ presentations: { ...s.presentations, [chatId]: presentation } }))
}

export function presetChatLandingPresentation(
  chatId: string,
  presentation: LandingChatPresentation,
): void {
  rememberChosen(chatId, presentation)
}

function heldPresentation(
  chosen: ChatPresentation,
  held: LandingChatPresentation | null,
): ChatPresentation {
  if (held === TERMINAL) return TERMINAL
  return held === CHAT && chosen === TERMINAL ? CHAT : chosen
}

function useChosenPresentation(
  shownChatId: string,
  held: LandingChatPresentation | null,
  recorded: LandingChatPresentation | null,
) {
  const splitEnabled = useSplitPresentationEnabled() && !IS_MOBILE
  const stored = useChatStore((s) => s.presentations[shownChatId])
  const [picked, setPicked] = useState<ChatPresentation | null>(null)
  const setChosen = useCallback(
    (next: ChatPresentation) => {
      rememberChosen(shownChatId, next)
      setPicked(next)
    },
    [shownChatId],
  )
  const unchosen = IS_MOBILE ? CHAT : (recorded ?? getDefaultChatPresentation())
  const carriesSplit = picked === SPLIT && splitEnabled && held !== TERMINAL
  const chosen = carriesSplit ? SPLIT : (stored ?? unchosen)
  return { chosen, setChosen, splitEnabled }
}

interface SplitPane {
  chatId: string
  returnOffered: boolean
  splitFocus: 'chat' | 'terminal'
}

function freshSplitPane(chatId: string): SplitPane {
  return { chatId, returnOffered: false, splitFocus: CHAT }
}

function useSplitPane(shownChatId: string) {
  const [held, setHeld] = useState(() => freshSplitPane(shownChatId))
  const pane = held.chatId === shownChatId ? held : freshSplitPane(shownChatId)
  const patch = useCallback(
    (next: Partial<SplitPane>) =>
      setHeld((current) => ({
        ...(current.chatId === shownChatId ? current : freshSplitPane(shownChatId)),
        ...next,
      })),
    [shownChatId],
  )
  const setReturnOffered = useCallback(
    (returnOffered: boolean) => patch({ returnOffered }),
    [patch],
  )
  const setSplitFocus = useCallback(
    (splitFocus: 'chat' | 'terminal') => patch({ splitFocus }),
    [patch],
  )
  return {
    returnOffered: pane.returnOffered,
    splitFocus: pane.splitFocus,
    setReturnOffered,
    setSplitFocus,
  }
}

export function useChatPresentation(
  shownChatId: string,
  splitContainerRef: Container,
  held: LandingChatPresentation | null = null,
  recorded: LandingChatPresentation | null = null,
) {
  const { chosen, setChosen, splitEnabled } = useChosenPresentation(shownChatId, held, recorded)
  const heldShown = heldPresentation(chosen, held)
  const presentation = heldShown === SPLIT && !splitEnabled ? CHAT : heldShown
  const splitting = presentation === SPLIT
  const splitPane = useSplitPane(shownChatId)

  const [splitSizes, setSplitSizes] = useState<[number, number]>(SPLIT_DEFAULT_SIZES)
  const splitStacked = useSplitMeasure(splitting ? splitContainerRef : null, deriveStacked, false)

  return {
    presentation,
    setPresentation: setChosen,
    splitEnabled,
    splitting,
    ...splitPane,
    splitSizes,
    setSplitSizes,
    splitStacked,
  }
}

function derivePaneViewPresentation(width: number, height: number): PaneViewPresentation {
  if (width === 0 && height === 0) return SIDE_BY_SIDE
  if (Math.max(width, height) < SPLIT_SIDE_BY_SIDE_MIN_PX) return TABS
  return width >= height ? SIDE_BY_SIDE : 'stacked'
}

export function usePaneViewPresentation(
  containerRef: RefObject<HTMLElement | null> | Container | null,
): PaneViewPresentation {
  const measured = useSplitMeasure(containerRef, derivePaneViewPresentation, SIDE_BY_SIDE)

  return containerRef ? measured : TABS
}

function measureGridSlack(column: HTMLElement): number | undefined {
  const element = column.querySelector('.xterm')
  const canvas = column.querySelector('.xterm canvas')
  if (!element || !canvas) return undefined
  const slack = element.getBoundingClientRect().right - canvas.getBoundingClientRect().right
  return Math.max(0, Math.round(slack))
}

function watchGridSlack(column: HTMLElement, setGridSlack: (slack: number) => void) {
  let frame = 0
  const measure = () => {
    const slack = measureGridSlack(column)
    if (slack !== undefined) setGridSlack(slack)
  }
  const remeasure = () => {
    cancelAnimationFrame(frame)
    frame = requestAnimationFrame(measure)
  }

  const resize = new ResizeObserver(remeasure)
  resize.observe(column)
  const mutation = new MutationObserver(remeasure)
  mutation.observe(column, { childList: true, subtree: true })
  remeasure()

  return () => {
    cancelAnimationFrame(frame)
    resize.disconnect()
    mutation.disconnect()
    setGridSlack(0)
  }
}

export function useTerminalGridSlack(columnRef: Container | null) {
  const [gridSlack, setGridSlack] = useState(0)

  useEffect(() => {
    const column = columnRef?.current
    if (!column) return undefined
    return watchGridSlack(column, setGridSlack)
  }, [columnRef])

  return gridSlack
}
