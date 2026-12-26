import { extensionStore } from '@/core/entities/extension/extension-store'
import { holdScope, onSignal } from '@/core/stream/stream'
import { apiFetch } from '@/lib/api/fetch'
import { report, reportBackground, UNREACHED } from '@/lib/errors/report'
import type { SlotFooter } from '@/sdk/slot/footer/slot-footer'
import type { SlotFooterState } from '@/sdk/slot/footer/slot-footer-state'
import type { AnswerView } from './answer-view'
import type { Contributor } from './contributor'
import { asking, contributorsOf, footersOf, lapsed, stateOf } from './footer-answers'
import { footerPath, type FooterQuestion } from './footer-question'

const HARD_STOP_MS = 2000
const NOT_READ = 'Could not load the new thread options'

export class FooterPull {
  private list: Contributor[] = []
  private expired = false
  private asked = 0
  private closed = false
  private hardStop: ReturnType<typeof setTimeout> | undefined
  private readonly releases: (() => void)[]

  constructor(
    private readonly question: FooterQuestion,
    private readonly told: () => void,
  ) {
    const { hostId, spaceId } = question
    const scope = `space:${spaceId}`
    this.releases = [
      holdScope(hostId, scope),
      onSignal(hostId, scope, 'slot.changed', () => void this.hear()),
    ]
    this.arm()
    void this.hear()
  }

  footers(): SlotFooter[] {
    return footersOf(this.list)
  }

  state(): SlotFooterState {
    const held = extensionStore.getState().hosts[this.question.hostId]?.contributions
    return stateOf(this.list, (id) => held?.find((extension) => extension.id === id)?.name ?? id)
  }

  retry(): void {
    const before = this.list
    this.list = asking(before)
    this.expired = false
    this.arm()
    this.told()
    void this.ask().catch((err: unknown) => {
      this.list = before
      this.told()
      report(err, { action: NOT_READ, fallback: UNREACHED })
    })
  }

  close(): void {
    this.closed = true
    clearTimeout(this.hardStop)
    this.releases.forEach((release) => release())
  }

  private arm(): void {
    clearTimeout(this.hardStop)
    this.hardStop = setTimeout(() => this.expire(), HARD_STOP_MS)
  }

  private expire(): void {
    this.expired = true
    this.list = lapsed(this.list)
    this.told()
  }

  private hear(): Promise<void> {
    return this.ask().catch((err: unknown) => reportBackground(err, { action: NOT_READ }))
  }

  private async ask(): Promise<void> {
    const turn = ++this.asked
    const stale = () => this.closed || turn !== this.asked
    const { hostId } = this.question
    const path = footerPath(this.question)
    try {
      const answers = await apiFetch<AnswerView[]>(path, { method: 'GET' }, undefined, hostId)
      if (stale()) return
      const list = contributorsOf(answers)
      this.list = this.expired ? lapsed(list) : list
      this.told()
    } catch (err) {
      if (!stale()) throw err
    }
  }
}
