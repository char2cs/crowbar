import { vi } from 'vitest'

const AGENTS = {
  phone: 'Mozilla/5.0 (iPhone; CPU iPhone OS 26_0 like Mac OS X) AppleWebKit/605.1.15',
  computer: 'Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/605.1.15',
  touchComputer: 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36',
}
const COARSE_QUERY = '(pointer: coarse)'

export function setDevice(device: keyof typeof AGENTS): void {
  vi.spyOn(navigator, 'userAgent', 'get').mockReturnValue(AGENTS[device])
  vi.spyOn(window, 'matchMedia').mockImplementation((media) => ({
    matches: device !== 'computer' && media === COARSE_QUERY,
    media,
    onchange: null,
    addListener: () => {},
    removeListener: () => {},
    addEventListener: () => {},
    removeEventListener: () => {},
    dispatchEvent: () => false,
  }))
}
