import { useSyncExternalStore } from 'react'

const COARSE = '(pointer: coarse)'

export function isCoarsePointer(): boolean {
  return window.matchMedia(COARSE).matches
}

function subscribe(listener: () => void): () => void {
  const query = window.matchMedia(COARSE)
  query.addEventListener('change', listener)
  return () => query.removeEventListener('change', listener)
}

export function useCoarsePointer(): boolean {
  return useSyncExternalStore(subscribe, isCoarsePointer)
}
