import { useStore } from 'zustand'
import { selectRoots, useSelect } from '@/core/entities/selection/select'
import { bufferSession } from '@/entries/buffer/buffer-session'

export function useReadOnlyReason(wsId: string | undefined): string | null {
  const shell = useStore(bufferSession, (s) => s.readOnlyReason)
  const branch = useSelect((s) => selectRoots(s)[wsId ?? '']?.readOnlyReason ?? null)
  return shell ?? branch
}
