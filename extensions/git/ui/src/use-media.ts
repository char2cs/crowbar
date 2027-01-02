import { useCallback, useSyncExternalStore } from 'react'

export function useMedia(media: string): boolean {
  const follow = useCallback(
    (changed: () => void) => {
      const query = window.matchMedia(media)
      query.addEventListener('change', changed)
      return () => query.removeEventListener('change', changed)
    },
    [media],
  )
  return useSyncExternalStore(follow, () => window.matchMedia(media).matches)
}
