import { followTheme, page } from '@crowbar/pane-sdk'
import { useCallback, useEffect, type RefCallback } from 'react'

export function useDialogPage(): RefCallback<HTMLElement> {
  useEffect(() => followTheme(page()), [])
  return useCallback((node: HTMLElement | null) => {
    if (!node || typeof ResizeObserver === 'undefined') return
    const observer = new ResizeObserver(() => page().setHeight(node.offsetHeight))
    observer.observe(node)
    return () => observer.disconnect()
  }, [])
}
