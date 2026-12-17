import { useCallback, useEffect, useRef, useState, type RefObject } from 'react'
import {
  getDefaultChatPresentation,
  useSplitPresentationEnabled,
  type ChatPresentation,
  type LandingChatPresentation,
} from '@/features/settings/lib/chat-presentation'
import { chatStore } from '@/features/agent/stores/chat-store'
import { IS_MOBILE } from '@/utils/platform'
import type { PaneViewPresentation } from '@/features/agent/hooks/pane-view-presentation'

const TERMINAL = 'terminal'
const CHAT = 'chat'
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

function lastChosen(chatId: string): ChatPresentation | undefined {
  return chatStore.getState().presentations[chatId]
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
  const seed = (chatId: string) =>
    lastChosen(chatId) ?? (IS_MOBILE ? CHAT : (recorded ?? getDefaultChatPresentation()))
  const [chosen, setChosenRaw] = useState<ChatPresentation>(() => seed(shownChatId))
  const setChosen = useCallback(
    (next: ChatPresentation) => {
      rememberChosen(shownChatId, next)
      setChosenRaw(next)
    },
    [shownChatId],
  )
  const [heldBefore, setHeldBefore] = useState(held)
  if (heldBefore !== held) {
    // react-doctor-disable-next-line no-adjust-state-on-prop-change -- accepted: the same documented pattern as the re-seed below; an effect would paint the hidden pick for a frame first.
    setHeldBefore(held)
    if (heldBefore !== null && held === null) setChosenRaw(heldBefore)
  }
  const [recordedBefore, setRecordedBefore] = useState(recorded)
  if (recordedBefore !== recorded) {
    // react-doctor-disable-next-line no-adjust-state-on-prop-change -- accepted: the pattern above; an effect would paint the preference for a frame first.
    setRecordedBefore(recorded)
    const unchosen = !IS_MOBILE && !lastChosen(shownChatId)
    if (recorded && unchosen) setChosenRaw(recorded)
  }
  const reseed = () => setChosenRaw(seed(shownChatId))
  return { chosen, setChosen, reseed }
}

export function useChatPresentation(
  shownChatId: string,
  splitContainerRef: Container,
  held: LandingChatPresentation | null = null,
  recorded: LandingChatPresentation | null = null,
) {
  const { chosen, setChosen, reseed } = useChosenPresentation(shownChatId, held, recorded)
  const splitEnabled = useSplitPresentationEnabled() && !IS_MOBILE
  const heldShown = heldPresentation(chosen, held)
  const presentation = heldShown === 'split' && !splitEnabled ? CHAT : heldShown
  const splitting = presentation === 'split'

  const [returnOffered, setReturnOffered] = useState(false)
  const [splitFocus, setSplitFocus] = useState<'chat' | 'terminal'>(CHAT)

  const [seededFor, setSeededFor] = useState(shownChatId)
  if (seededFor !== shownChatId) {
    // react-doctor-disable-next-line no-adjust-state-on-prop-change -- accepted: React's documented "adjust state when a prop changes" pattern. An effect would paint the previous chat's surface for a frame first, which is the flicker this exists to avoid.
    setSeededFor(shownChatId)
    if (!splitting) reseed()
    setReturnOffered(false)
    setSplitFocus(CHAT)
  }

  const [splitSizes, setSplitSizes] = useState<[number, number]>(SPLIT_DEFAULT_SIZES)
  const splitStacked = useSplitMeasure(splitting ? splitContainerRef : null, deriveStacked, false)

  return {
    presentation,
    setPresentation: setChosen,
    splitEnabled,
    splitting,
    returnOffered,
    setReturnOffered,
    splitFocus,
    setSplitFocus,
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
  }
}

export function useTerminalGridSlack(columnRef: Container | null) {
  const [gridSlack, setGridSlack] = useState(0)

  useEffect(() => {
    const column = columnRef?.current
    if (column) return watchGridSlack(column, setGridSlack)
    setGridSlack(0)
    return undefined
  }, [columnRef])

  return gridSlack
}
