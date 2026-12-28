import type { CodeViewItem } from '@pierre/diffs'
import { vi } from 'vitest'
import type { ReviewThread } from '@/review/thread/review-thread'

type Item = CodeViewItem<ReviewThread>

export const ITEM_HEIGHT = 100

export class FakeViewer {
  items: Item[] = []
  scrollTop = 0
  readonly render = vi.fn()
  readonly scrollTo = vi.fn(({ id, offset = 0 }: { id: string; offset?: number }) => {
    this.scrollTop = (this.getTopForItem(id) ?? 0) - offset
  })

  readonly clearSelectedLines = vi.fn()
  readonly getSelectedLines = vi.fn<() => { id: string } | null>(() => null)

  readonly setItems = vi.fn((items: Item[]) => {
    const at = Math.floor(this.scrollTop / ITEM_HEIGHT)
    const within = this.scrollTop % ITEM_HEIGHT
    const top = this.items.at(at)
    this.items = items
    if (top) this.scrollTop = (this.getTopForItem(top.id) ?? 0) + within
  })

  readonly updateItem = vi.fn((item: Item) => {
    this.items = this.items.map((shown) => (shown.id === item.id ? item : shown))
    return true
  })

  getItem(id: string): Item | undefined {
    return this.items.find((item) => item.id === id)
  }

  getScrollTop(): number {
    return this.scrollTop
  }

  getHeight(): number {
    return ITEM_HEIGHT / 2
  }

  getTopForItem(id: string): number | undefined {
    const at = this.items.findIndex((item) => item.id === id)
    return at < 0 ? undefined : at * ITEM_HEIGHT
  }

  diffOf(id: string) {
    const item = this.getItem(id)
    if (item?.type !== 'diff') throw new Error(`${id} is not shown as a diff`)
    return item.fileDiff
  }

  ids(): string[] {
    return this.items.map((item) => item.id)
  }

  handle() {
    return {
      getInstance: () => this,
      getItem: (id: string) => this.getItem(id),
      updateItem: this.updateItem,
      scrollTo: this.scrollTo,
      getSelectedLines: this.getSelectedLines,
      clearSelectedLines: this.clearSelectedLines,
    }
  }
}
