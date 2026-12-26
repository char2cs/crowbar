import * as React from 'react'

function hideIndicatorElement(indicator: HTMLDivElement | null) {
  if (!indicator) return

  indicator.style.display = 'none'
  indicator.style.removeProperty('left')
}

function showIndicatorElement(indicator: HTMLDivElement | null, offset: number) {
  if (!indicator) return

  indicator.style.display = 'block'
  indicator.style.left = `${offset}px`
}

export function useResizeIndicator(ref: React.RefObject<HTMLDivElement | null>) {
  const hide = React.useCallback(() => hideIndicatorElement(ref.current), [ref])
  const showAt = React.useCallback(
    (offset: number) => showIndicatorElement(ref.current, offset),
    [ref],
  )

  return React.useMemo(() => ({ hide, showAt }), [hide, showAt])
}
