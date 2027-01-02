import type { UIEvent } from 'react'

const ROW = '[data-row]'

const ABOVE = {
  seams: ['above', 'both'],
  joined: '.agent-prose > table:last-child',
  beside: (of: Element) => of.previousElementSibling,
}
const BELOW = {
  seams: ['below', 'both'],
  joined: '.agent-prose > table:first-child',
  beside: (of: Element) => of.nextElementSibling,
}

function nextTable(table: Element, { seams, joined, beside }: typeof ABOVE): Element | null {
  const row = table.closest(ROW)
  const seam = row?.querySelector<HTMLElement>('[data-seam]')?.dataset.seam
  const isCut = !!seam && seams.includes(seam) && !beside(table)
  return row && isCut ? (beside(row)?.querySelector(joined) ?? null) : null
}

function* tablesTowards(table: Element, side: typeof ABOVE): Generator<Element> {
  const next = nextTable(table, side)
  if (!next) return
  yield next
  yield* tablesTowards(next, side)
}

const runOf = (table: Element) => [...tablesTowards(table, ABOVE), ...tablesTowards(table, BELOW)]

export class TablesInStep {
  private readonly moved = new WeakMap<Element, number>()

  readonly follow = ({ target }: UIEvent) => {
    if (!(target instanceof HTMLTableElement)) return
    const { scrollLeft } = target
    if (this.moved.get(target) === scrollLeft) return
    this.moved.delete(target)
    for (const table of runOf(target)) {
      this.moved.set(table, scrollLeft)
      table.scrollLeft = scrollLeft
    }
  }
}

export function joinTables(row: HTMLElement) {
  for (const table of row.querySelectorAll('.agent-prose > table')) {
    const leader = runOf(table).find(({ scrollLeft }) => scrollLeft > 0)
    if (leader) table.scrollLeft = leader.scrollLeft
  }
}
