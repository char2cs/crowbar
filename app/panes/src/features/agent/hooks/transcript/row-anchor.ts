export interface RowAnchor {
  held: Element
  offset: number
  row?: string
  rowOffset?: number
  below?: RowAnchor
}

const topOf = (scroller: HTMLElement) => scroller.getBoundingClientRect().top

const firstBelow = (elements: Iterable<Element>, top: number) =>
  Array.from(elements).find((element) => element.getBoundingClientRect().bottom > top)

const rowIn = (scroller: HTMLElement, id: string | undefined) =>
  id === undefined ? undefined : scroller.querySelector(`[data-row="${CSS.escape(id)}"]`)

const distanceFrom = (element: Element, top: number) => element.getBoundingClientRect().top - top

export function readRowAnchor(scroller: HTMLElement): RowAnchor | null {
  const top = topOf(scroller)
  const rows = [...scroller.querySelectorAll<HTMLElement>('[data-index]')]
  const anchorOf = (row: HTMLElement): RowAnchor => {
    const offset = distanceFrom(row, top)
    return { held: row, offset, row: row.dataset.row, rowOffset: offset }
  }
  const first = firstBelow(rows, top) as HTMLElement | undefined
  if (!first) return null
  let held: Element = first
  for (let part = firstBelow(held.children, top); part; part = firstBelow(held.children, top)) {
    held = part
  }
  const next = rows[rows.indexOf(first) + 1]
  const below = next && anchorOf(next)
  return { ...anchorOf(first), held, offset: distanceFrom(held, top), below }
}

export function rowDrift(scroller: HTMLElement, anchor: RowAnchor | null): number | null {
  if (!anchor) return null
  const top = topOf(scroller)
  if (scroller.contains(anchor.held)) return distanceFrom(anchor.held, top) - anchor.offset
  const again = rowIn(scroller, anchor.row)
  if (again) return distanceFrom(again, top) - (anchor.rowOffset ?? 0)
  return rowDrift(scroller, anchor.below ?? null)
}
