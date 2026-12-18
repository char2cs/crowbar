import { useStore } from 'zustand'
import { bufferSession } from '@/entries/buffer-session'

export function useReadOnlyReason(): string | null {
  return useStore(bufferSession, (s) => s.readOnlyReason)
}
