import { vi } from 'vitest'

export function pointer(coarse: boolean) {
  const listeners = new Set<() => void>()
  const query = {
    matches: coarse,
    addEventListener: (_type: string, listener: () => void) => listeners.add(listener),
    removeEventListener: (_type: string, listener: () => void) => listeners.delete(listener),
  }
  vi.spyOn(window, 'matchMedia').mockReturnValue(query as unknown as MediaQueryList)
  return {
    listeners,
    turn(next: boolean) {
      query.matches = next
      listeners.forEach((listener) => listener())
    },
  }
}
