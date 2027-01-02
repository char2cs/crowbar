import { useSyncExternalStore } from 'react'

function subscribe(listener: () => void): () => void {
  const observer = new MutationObserver(listener)
  observer.observe(document.documentElement, { attributes: true, attributeFilter: ['style'] })
  return () => observer.disconnect()
}

export function useRootProperty(name: string): string {
  return useSyncExternalStore(subscribe, () =>
    document.documentElement.style.getPropertyValue(name).trim(),
  )
}
