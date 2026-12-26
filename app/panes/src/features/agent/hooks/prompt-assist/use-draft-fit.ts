import { useCallback, useRef, type RefObject } from 'react'
import { keepCaretInView } from '@/features/agent/lib/keep-caret-in-view'
import { layoutHeight } from '@/lib/styling/layout-size'

type Report = RefObject<((height: number) => void) | undefined>

function reportHeight(sheet: HTMLElement, doc: HTMLElement, report: Report) {
  const card = doc.parentElement
  if (!card) return
  report.current?.(Math.ceil(layoutHeight(card) - layoutHeight(doc) + layoutHeight(sheet)))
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
