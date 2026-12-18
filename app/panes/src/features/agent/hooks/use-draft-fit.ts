import { useCallback, useRef, type RefObject } from 'react'
import { layoutHeight } from '@/lib/styling/layout-size'

const CARET_ROOM_PX = 8

type Report = RefObject<((height: number) => void) | undefined>

function reportHeight(sheet: HTMLElement, doc: HTMLElement, report: Report) {
  const card = doc.parentElement
  if (!card) return
  report.current?.(Math.ceil(layoutHeight(card) - layoutHeight(doc) + layoutHeight(sheet)))
}

function caretBox(doc: HTMLElement): DOMRect | null {
  const selection = window.getSelection()
  const node = selection?.focusNode
  if (!node || !doc.contains(node)) return null
  const range = document.createRange()
  range.setStart(node, selection.focusOffset)
  const box = range.getBoundingClientRect()
  if (box.height > 0) return box
  const line = node instanceof Element ? node : node.parentElement
  return line?.getBoundingClientRect() ?? null
}

function keepCaretInView(doc: HTMLElement) {
  const caret = caretBox(doc)
  if (!caret) return
  const view = doc.getBoundingClientRect()
  const below = caret.bottom - view.bottom
  if (below > 0) doc.scrollTop += below + CARET_ROOM_PX
  const above = view.top - caret.top
  if (above > 0) doc.scrollTop -= above + CARET_ROOM_PX
}

function watch(sheet: HTMLElement, report: Report) {
  const doc = sheet.parentElement
  if (!doc) return
  const fit = () => {
    reportHeight(sheet, doc, report)
    keepCaretInView(doc)
  }
  const observer = new ResizeObserver(fit)
  observer.observe(sheet)
  observer.observe(doc)
  return () => observer.disconnect()
}

export function useDraftFit(onHeight: Report['current']) {
  const report = useRef(onHeight)
  report.current = onHeight
  return useCallback(
    (sheet: HTMLDivElement | null) => (sheet ? watch(sheet, report) : undefined),
    [],
  )
}
