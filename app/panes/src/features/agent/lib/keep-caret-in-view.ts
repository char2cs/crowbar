const CARET_ROOM_PX = 8

function caretBox(scroller: HTMLElement): DOMRect | null {
  const selection = window.getSelection()
  const node = selection?.focusNode
  if (!node || !scroller.contains(node)) return null
  const range = document.createRange()
  range.setStart(node, selection.focusOffset)
  const box = range.getBoundingClientRect()
  if (box.height > 0) return box
  const line = node instanceof Element ? node : node.parentElement
  return line?.getBoundingClientRect() ?? null
}

export function keepCaretInView(scroller: HTMLElement, roomBelow = 0) {
  const caret = caretBox(scroller)
  if (!caret) return
  const view = scroller.getBoundingClientRect()
  const below = caret.bottom + roomBelow - view.bottom
  if (below > 0) scroller.scrollTop += below + CARET_ROOM_PX
  const above = view.top - caret.top
  if (above > 0) scroller.scrollTop -= above + CARET_ROOM_PX
}
