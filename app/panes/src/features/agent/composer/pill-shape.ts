import { layoutHeight } from '@/lib/styling/layout-size'

export const COMPOSER_LINE_HEIGHT = 20

const WRAPPED_HEIGHT = COMPOSER_LINE_HEIGHT + 6

export function watchPillShape(box: HTMLElement) {
  const pill = box.closest('.pill')
  if (!pill) return
  const mark = () => {
    const height = layoutHeight(box)
    if (height > 0) pill.toggleAttribute('data-multi', height > WRAPPED_HEIGHT)
  }
  mark()
  const observer = new ResizeObserver(mark)
  observer.observe(box)
  return () => observer.disconnect()
}
