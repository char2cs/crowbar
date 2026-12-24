import { useCallback, useLayoutEffect, useState, type RefObject } from 'react'
import { fitCount } from '@/features/agent/composer/new-thread-footer/fit-count'

const CHIP_GAP_PX = 4
const MORE_WIDTH_PX = 44

function chipsOf(row: HTMLElement): HTMLElement[] {
  return Array.from(row.querySelectorAll<HTMLElement>('[data-footer-chip]'))
}

function measured(row: HTMLElement): number {
  const chips = chipsOf(row)
  const more = row.querySelector<HTMLElement>('[data-footer-more]')
  const widths = chips.map((chip) => chip.offsetWidth + CHIP_GAP_PX)
  return fitCount(widths, row.clientWidth, (more?.offsetWidth ?? MORE_WIDTH_PX) + CHIP_GAP_PX)
}

export function keepInReach(node: Element | null): void {
  const collapsed = node?.closest('[data-footer-chip][inert]')
  collapsed?.parentElement?.querySelector<HTMLElement>('[data-footer-more]')?.focus()
}

export function useFittingCount(
  row: RefObject<HTMLElement | null>,
  keys: readonly string[],
): { fit: number | undefined; current: boolean } {
  const total = keys.length
  const shown = keys.join('|')
  const [counted, setCounted] = useState<{ shown: string; fit: number }>()
  const measure = useCallback(() => {
    if (!row.current) return
    const fit = measured(row.current)
    setCounted((last) => (last?.shown === shown && last.fit === fit ? last : { shown, fit }))
  }, [row, shown])
  useLayoutEffect(() => {
    const element = row.current
    if (!element) return
    measure()
    const observer = new ResizeObserver(measure)
    observer.observe(element)
    chipsOf(element).forEach((chip) => observer.observe(chip))
    return () => observer.disconnect()
  }, [row, measure])
  const current = counted?.shown === shown
  const fit = counted && (counted.shown || !total) ? Math.min(counted.fit, total) : undefined
  const overflowing = current && fit !== undefined && fit < total
  useLayoutEffect(() => {
    if (overflowing) measure()
  }, [overflowing, measure])
  useLayoutEffect(() => {
    const held = document.activeElement
    if (row.current?.contains(held)) keepInReach(held)
  }, [row, counted])
  return { fit, current }
}
