import { useMedia } from '@/use-media'

export function useCoarsePointer(): boolean {
  return useMedia('(pointer: coarse)')
}
