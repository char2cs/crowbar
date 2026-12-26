export interface RowAnchor {
  held: Element
  offset: number
}

const topOf = (scroller: HTMLElement) => scroller.getBoundingClientRect().top

const firstBelow = (elements: Iterable<Element>, top: number) =>
  Array.from(elements).find((element) => element.getBoundingClientRect().bottom > top)

export function readRowAnchor(scroller: HTMLElement): RowAnchor | null {
  const top = topOf(scroller)
  let held = firstBelow(scroller.querySelectorAll('[data-index]'), top)
  if (!held) return null
  for (let next = firstBelow(held.children, top); next; next = firstBelow(held.children, top)) {
    held = next
  }
  return { held, offset: held.getBoundingClientRect().top - top }
}

export function rowDrift(scroller: HTMLElement, anchor: RowAnchor | null): number | null {
  if (!anchor || !scroller.contains(anchor.held)) return null
  return anchor.held.getBoundingClientRect().top - topOf(scroller) - anchor.offset
}
