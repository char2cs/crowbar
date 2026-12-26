const ATTRIBUTE = 'data-editor-selecting'
const ATTRIBUTE_VALUE = '1'

class SelectionDragCounter {
  private depth = 0

  get active(): boolean {
    return this.depth > 0
  }

  begin(): void {
    this.depth++
    if (this.depth === 1) markSelecting()
  }

  end(): void {
    if (this.depth === 0) return
    this.depth--
    if (this.depth === 0) unmarkSelecting()
  }
}

function markSelecting(): void {
  if (typeof document === 'undefined') return
  document.documentElement.setAttribute(ATTRIBUTE, ATTRIBUTE_VALUE)
}

function unmarkSelecting(): void {
  if (typeof document === 'undefined') return
  document.documentElement.removeAttribute(ATTRIBUTE)
}

const counter = new SelectionDragCounter()

export const isSelectionDragging = (): boolean => counter.active

export const beginSelectionDrag = (): void => counter.begin()

export const endSelectionDrag = (): void => counter.end()
