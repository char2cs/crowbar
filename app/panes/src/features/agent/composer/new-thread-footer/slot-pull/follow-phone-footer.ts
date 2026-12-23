import { followFooterFeed } from '@/features/agent/composer/new-thread-footer/feed/footer-feed'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { subscribeHostResolution } from '@/lib/host/host-resolve'
import type { SlotFooter } from '@/sdk/slot/footer/slot-footer'
import type { SlotFooterState } from '@/sdk/slot/footer/slot-footer-state'
import { FooterPull } from './footer-pull'
import { questionKey, shownQuestion } from './footer-question'

type Listener<T> = (value: T) => void

function listen<T>(listeners: Set<Listener<T>>, listener: Listener<T>): () => void {
  listeners.add(listener)
  return () => listeners.delete(listener)
}

class ShownFooter {
  private pull: FooterPull | null = null
  private key = ''
  private readonly footerListeners = new Set<Listener<SlotFooter[]>>()
  private readonly stateListeners = new Set<Listener<SlotFooterState>>()

  newThreadFooters = (): SlotFooter[] => this.pull?.footers() ?? []

  newThreadFooterState = (): SlotFooterState =>
    this.pull?.state() ?? { waiting: [], didNotAnswer: [] }

  onNewThreadFooters = (listener: Listener<SlotFooter[]>) => listen(this.footerListeners, listener)

  onNewThreadFooterState = (listener: Listener<SlotFooterState>) =>
    listen(this.stateListeners, listener)

  retryNewThreadFooter = (): void => this.pull?.retry()

  follow = (): void => {
    const question = shownQuestion()
    const key = questionKey(question)
    if (key === this.key) return
    this.close()
    this.key = key
    this.pull = question && new FooterPull(question, this.tell)
    this.tell()
  }

  close(): void {
    this.pull?.close()
    this.pull = null
  }

  private tell = (): void => {
    this.footerListeners.forEach((listener) => listener(this.newThreadFooters()))
    this.stateListeners.forEach((listener) => listener(this.newThreadFooterState()))
  }
}

export function followPhoneFooter(): () => void {
  const shown = new ShownFooter()
  const stopFeed = followFooterFeed(shown)
  const stops = [windowPaneStore.subscribe(shown.follow), subscribeHostResolution(shown.follow)]
  shown.follow()
  return () => {
    stops.forEach((stop) => stop())
    shown.close()
    stopFeed()
  }
}
