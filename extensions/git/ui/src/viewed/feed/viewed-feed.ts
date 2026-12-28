import type { ReviewChanged } from '@/frame/review-changed'
import { changesOf, withChange, type ViewedChange } from '@/viewed/viewed-change'
import type { ViewedMarks } from '@/viewed/viewed-marks'
import type { ShownMarks } from './shown-marks'
import type { StoredMarks } from './stored-marks'
import { readMarks, sendChange } from './viewed-api'

export const NO_MARKS: ShownMarks = { marks: new Map(), failed: false }

interface Heard {
  owner: string | null
  change: ViewedChange
}

export class ViewedFeed {
  private marks: ViewedMarks = NO_MARKS.marks
  private owner: string | null = null
  private heard: Heard[] | null = null
  private round = 0

  constructor(
    private readonly wsId: string,
    private readonly show: (shown: ShownMarks) => void,
  ) {}

  async read(): Promise<void> {
    const round = ++this.round
    this.heard ??= []
    try {
      const stored = await readMarks(this.wsId)
      if (round === this.round) this.settle(stored)
    } catch {
      if (round === this.round) this.show({ marks: this.marks, failed: true })
    }
  }

  stop(): void {
    this.round = -1
  }

  hear(changed: ReviewChanged): void {
    changesOf(changed).forEach((change) => this.take({ owner: changed.workspace, change }))
  }

  change(change: ViewedChange): void {
    this.take({ owner: this.owner, change })
    sendChange(this.wsId, change).catch(() => this.recover())
  }

  private recover(): void {
    if (this.round > 0) void this.read()
  }

  private settle({ owner, marks }: StoredMarks): void {
    const heard = this.heard ?? []
    this.heard = null
    this.owner = owner
    this.marks = marks
    heard.filter((entry) => this.concerns(entry)).forEach((entry) => this.apply(entry.change))
    this.show({ marks: this.marks, failed: false })
  }

  private take(entry: Heard): void {
    this.heard?.push(entry)
    if (!this.concerns(entry)) return
    this.apply(entry.change)
    this.show({ marks: this.marks, failed: false })
  }

  private concerns(entry: Heard): boolean {
    return entry.owner === null || entry.owner === this.owner
  }

  private apply(change: ViewedChange): void {
    if (change.marks.length > 0) this.marks = withChange(this.marks, change)
  }
}
