import { useSyncExternalStore } from 'react'

const COARSE = '(pointer: coarse)'

function follow(changed: () => void): () => void {
  const query = window.matchMedia(COARSE)
  query.addEventListener('change', changed)
  return () => query.removeEventListener('change', changed)
}

function isCoarse(): boolean {
  return window.matchMedia(COARSE).matches
}

export function useCoarsePointer(): boolean {
  return useSyncExternalStore(follow, isCoarse)
}
