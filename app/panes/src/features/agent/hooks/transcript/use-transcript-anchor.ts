import { useLayoutEffect, useState } from 'react'
import {
  createFollowScroll,
  type FollowScroll,
} from '@/features/agent/hooks/transcript/follow-scroll'
import {
  readRowAnchor,
  rowDrift,
  type RowAnchor,
} from '@/features/agent/hooks/transcript/row-anchor'
import type { TranscriptScrollPosition } from '@/features/agent/hooks/transcript/transcript-scroll-position'
import { isPhone } from '@/lib/shell/platform'
import type { TranscriptAnchor } from '@/features/agent/hooks/transcript/transcript-anchor'

const STICK_SLACK = 96
const AWAY_VIEWPORT_DIVISOR = 3
const AWAY_VIEWPORTS = 1 / AWAY_VIEWPORT_DIVISOR
const EASE_DONE_PX = 1
const SCROLL_ECHO_PX = 1
const READ_UP_KEYS = ['ArrowUp', 'PageUp', 'Home']
const TYPING_TAGS = ['INPUT', 'TEXTAREA']
const WHEEL_JITTER_PX = 4
const WHEEL_PIXEL_MODE = 0

interface UseTranscriptAnchorOptions {
  loadingHistory?: boolean
  initialPosition?: TranscriptScrollPosition | null
  onPositionChange?: (position: TranscriptScrollPosition) => void
  visible?: boolean
  arriving?: boolean
  onWrite?: (top: number) => void
}

const MEASURED = 'measured'
const SETTLED = 'settled'

type CommitPhase = typeof MEASURED | typeof SETTLED

interface Arrival {
  land: boolean
  correcting: boolean
}

function takenInside(target: EventTarget, scroller: HTMLElement | null): boolean {
  for (let el = target instanceof Element ? target : null; el && el !== scroller;) {
    const scrolls =
      el.scrollHeight > el.clientHeight && /auto|scroll/.test(getComputedStyle(el).overflowY)
    if (scrolls && el.scrollTop > 0) return true
    el = el.parentElement
  }
  return false
}

const typing = (target: EventTarget) =>
  target instanceof HTMLElement &&
  (target.isContentEditable || TYPING_TAGS.includes(target.tagName))

const readsUp = (event: React.KeyboardEvent) =>
  READ_UP_KEYS.includes(event.key) || (event.key === ' ' && event.shiftKey)

const distanceFromBottomOf = (el: HTMLElement) => el.scrollHeight - el.scrollTop

class AnchorEngine {
  options: UseTranscriptAnchorOptions
  readonly scrollRef: { current: HTMLDivElement | null } = { current: null }
  private stuck: boolean
  private fromBottom: number | null
  private follow: FollowScroll | null = null
  private written: number | null = null
  private easeFrom: number | null = null
  private landNext = true
  private bottom: number | null = null
  private holding = false
  private reading = false
  private seen: number | null = null
  private place: RowAnchor | null = null
  private touchY: number | null = null
  private wasMeasuring = false
  private shown: boolean
  private away = false
  private readonly listeners = new Set<() => void>()

  constructor(options: UseTranscriptAnchorOptions) {
    this.options = options
    this.stuck = options.initialPosition?.stuck ?? true
    this.fromBottom = options.initialPosition?.distanceFromBottom ?? null
    this.shown = options.visible ?? true
  }

  private notify() {
    for (const listener of this.listeners) listener()
  }

  judgeAway = () => {
    const el = this.scrollRef.current
    if (!el || el.clientHeight === 0) return
    const room = el.scrollHeight - el.scrollTop - el.clientHeight
    const next = !this.stuck && room > el.clientHeight * AWAY_VIEWPORTS
    const unchanged = next === this.away || (next && this.wasMeasuring)
    if (unchanged) return
    this.away = next
    this.notify()
  }

  setStuck = (next: boolean) => {
    if (this.stuck === next) return
    this.stuck = next
    this.notify()
    this.judgeAway()
  }

  wrote = (top: number) => {
    this.written = top
    this.seen = top
    this.options.onWrite?.(top)
  }

  private write(el: HTMLElement, top: number) {
    el.scrollTop = top
    this.wrote(el.scrollTop)
  }

  private holdRow(el: HTMLElement, { land }: Arrival): boolean {
    const settled = this.seen !== null && Math.abs(el.scrollTop - this.seen) <= SCROLL_ECHO_PX
    const drift = land || settled ? rowDrift(el, this.place) : null
    if (drift === null) return false
    if (drift !== 0) this.write(el, el.scrollTop + drift)
    this.fromBottom = distanceFromBottomOf(el)
    return true
  }

  private shortfall(el: HTMLElement): number {
    return isPhone() && !this.wasMeasuring ? el.clientHeight : 0
  }

  private keepAway(el: HTMLElement, keep: number | null): boolean {
    if (keep === null || keep <= el.scrollHeight + this.shortfall(el)) {
      if (keep !== null) this.write(el, Math.max(0, el.scrollHeight - keep))
      this.fromBottom = distanceFromBottomOf(el)
      const awaited = this.wasMeasuring && this.place !== null
      if (!awaited) this.place = readRowAnchor(el)
      return true
    }
    if (this.wasMeasuring) {
      this.landNext = this.holding = true
      return true
    }
    this.setStuck(true)
    return false
  }

  private holdPlace(el: HTMLElement, arrival: Arrival): boolean {
    return this.holdRow(el, arrival) || this.keepAway(el, arrival.land ? this.fromBottom : null)
  }

  private repositions(el: HTMLElement, target: number, from: number, arrival: Arrival): boolean {
    const { loadingHistory, arriving } = this.options
    const settling = arrival.land || loadingHistory === true || arriving !== true
    return (
      settling || target - from > el.clientHeight || (arrival.correcting && this.easeFrom === null)
    )
  }

  private jumpTo(el: HTMLElement, target: number) {
    if (el.scrollTop < target) this.write(el, target)
    this.easeFrom = null
  }

  private followBottom(el: HTMLElement, arrival: Arrival) {
    const target = el.scrollHeight - el.clientHeight
    const moved = target !== this.bottom
    this.bottom = target
    if (!moved && !arrival.land) return
    const gap = target - el.scrollTop
    if (gap <= EASE_DONE_PX) this.easeFrom = null
    const from = Math.min(this.easeFrom ?? el.scrollTop, el.scrollTop)
    const reposition = this.repositions(el, target, from, arrival)
    if (reposition) this.jumpTo(el, target)
    if (!reposition && gap > EASE_DONE_PX) this.easeToward(from, target)
    this.fromBottom = distanceFromBottomOf(el)
  }

  private easeToward(from: number, target: number) {
    this.easeFrom = from
    this.follow?.setTarget(target)
  }

  resync = (correcting = false) => {
    const el = this.scrollRef.current
    if (!el || el.clientHeight === 0) return
    const arrival = { land: this.landNext, correcting }
    this.landNext = false
    this.holding = false
    if (!this.stuck && this.holdPlace(el, arrival)) return
    this.followBottom(el, arrival)
  }

  private position(el: HTMLElement): TranscriptScrollPosition {
    const live = el.clientHeight > 0 && !this.holding
    return {
      stuck: this.stuck,
      distanceFromBottom: live
        ? distanceFromBottomOf(el)
        : (this.fromBottom ?? distanceFromBottomOf(el)),
    }
  }

  attach(): (() => void) | undefined {
    const el = this.scrollRef.current
    if (!el) return
    const build = () => createFollowScroll(el, this.wrote)
    this.follow = build()
    const onFocus = () => {
      this.follow?.stop()
      this.follow = build()
      this.bottom = null
      this.resync()
    }
    window.addEventListener('focus', onFocus)
    return () => {
      window.removeEventListener('focus', onFocus)
      this.follow?.stop()
      this.follow = null
      this.options.onPositionChange?.(this.position(el))
    }
  }

  reveal() {
    if (!this.shown) {
      this.landNext = true
      this.resync()
    }
    this.shown = true
  }

  hide() {
    this.shown = false
  }

  private commit(phase: CommitPhase) {
    const correcting = this.wasMeasuring
    this.wasMeasuring = phase === MEASURED
    this.resync(correcting)
    this.judgeAway()
  }

  afterMeasuredCommit = () => this.commit(MEASURED)

  afterSettledCommit = () => this.commit(SETTLED)

  notifyReflow = () => {
    this.landNext = true
    this.resync()
  }

  noteScrollWrite = () => {
    this.written = this.scrollRef.current?.scrollTop ?? null
    this.seen = this.written
  }

  stick = () => {
    this.setStuck(true)
    this.reading = false
  }

  keepPlace = () => {
    this.landNext = true
  }

  holdsBottom = () => this.stuck

  awayFromEnd = () => this.away

  subscribe = (listener: () => void) => {
    this.listeners.add(listener)
    return () => void this.listeners.delete(listener)
  }

  private endToReach(el: HTMLElement): number {
    const end = el.scrollHeight - el.clientHeight
    const follows = isPhone() && this.stuck && this.written !== null
    return follows ? Math.min(end, this.bottom ?? end) : end
  }

  onScroll = () => {
    const el = this.scrollRef.current
    if (!el) return
    const echo = this.written !== null && Math.abs(el.scrollTop - this.written) <= SCROLL_ECHO_PX
    if (echo) return
    const end = this.endToReach(el)
    this.written = null
    const rising = this.seen !== null && el.scrollTop < this.seen - SCROLL_ECHO_PX
    this.seen = el.scrollTop
    this.fromBottom = distanceFromBottomOf(el)
    this.place = readRowAnchor(el)
    if (this.reading && rising) return
    this.setStuck(end - el.scrollTop <= STICK_SLACK)
    if (this.stuck) this.reading = false
    this.judgeAway()
  }

  letGo = () => {
    if (!this.stuck) return
    this.setStuck(false)
    this.reading = true
    this.easeFrom = null
    this.follow?.pause()
    const el = this.scrollRef.current
    if (!el) return
    this.fromBottom = distanceFromBottomOf(el)
    this.place = readRowAnchor(el)
  }

  private onWheel = (event: React.WheelEvent) => {
    const jitter = event.deltaMode === WHEEL_PIXEL_MODE && event.deltaY > -WHEEL_JITTER_PX
    const sideways = Math.abs(event.deltaX) >= Math.abs(event.deltaY)
    const ignored = event.deltaY >= 0 || jitter || sideways || event.ctrlKey
    if (ignored) return
    if (!takenInside(event.target, this.scrollRef.current)) this.letGo()
  }

  private onKeyDown = (event: React.KeyboardEvent) => {
    if (!readsUp(event) || typing(event.target)) return
    if (!takenInside(event.target, this.scrollRef.current)) this.letGo()
  }

  private onTouchStart = (event: React.TouchEvent) => {
    this.touchY = event.touches[0]?.clientY ?? null
  }

  private onTouchMove = (event: React.TouchEvent) => {
    const y = event.touches[0]?.clientY
    const rising = y !== undefined && this.touchY !== null && y > this.touchY
    if (rising) this.letGo()
  }

  readonly intent = {
    onWheel: this.onWheel,
    onKeyDown: this.onKeyDown,
    onTouchStart: this.onTouchStart,
    onTouchMove: this.onTouchMove,
  }
}

export function useTranscriptAnchor(options: UseTranscriptAnchorOptions = {}): TranscriptAnchor {
  const [anchor] = useState(() => new AnchorEngine(options))
  anchor.options = options

  useLayoutEffect(() => anchor.attach(), [anchor])

  useLayoutEffect(() => {
    if (options.visible ?? true) anchor.reveal()
    if (!(options.visible ?? true)) anchor.hide()
  }, [anchor, options.visible])

  return {
    scrollRef: anchor.scrollRef,
    onScroll: anchor.onScroll,
    intent: anchor.intent,
    afterMeasuredCommit: anchor.afterMeasuredCommit,
    afterSettledCommit: anchor.afterSettledCommit,
    notifyReflow: anchor.notifyReflow,
    noteScrollWrite: anchor.noteScrollWrite,
    stick: anchor.stick,
    letGo: anchor.letGo,
    keepPlace: anchor.keepPlace,
    holdsBottom: anchor.holdsBottom,
    awayFromEnd: anchor.awayFromEnd,
    subscribe: anchor.subscribe,
  }
}
