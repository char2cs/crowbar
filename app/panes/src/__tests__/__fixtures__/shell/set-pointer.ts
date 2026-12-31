import { vi } from 'vitest'

const COARSE_QUERY = '(pointer: coarse)'

export function setPointer(pointer: 'coarse' | 'fine'): void {
  vi.spyOn(window, 'matchMedia').mockImplementation((media) => ({
    matches: pointer === 'coarse' && media === COARSE_QUERY,
    media,
    onchange: null,
    addListener: () => {},
    removeListener: () => {},
    addEventListener: () => {},
    removeEventListener: () => {},
    dispatchEvent: () => false,
  }))
}
