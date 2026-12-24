import { useLayoutEffect, useState, type RefObject } from 'react'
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

export function useFittingCount(
  row: RefObject<HTMLElement | null>,
  keys: readonly string[],
): number {
  const total = keys.length
  const shown = keys.join('|')
  const [fit, setFit] = useState(total)
  useLayoutEffect(() => {
    const element = row.current
    if (!element) return
    const measure = () => setFit(measured(element))
    measure()
    const observer = new ResizeObserver(measure)
    observer.observe(element)
    chipsOf(element).forEach((chip) => observer.observe(chip))
    return () => observer.disconnect()
  }, [row, shown])
  return Math.min(fit, total)
}
