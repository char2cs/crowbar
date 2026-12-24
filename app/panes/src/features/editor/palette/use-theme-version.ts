import { useSyncExternalStore } from 'react'

const SERVER_VERSION = 0
const UNDEFINED = 'undefined'

class ThemeVersionStore {
  private version = 0
  private readonly listeners = new Set<() => void>()
  private observer: MutationObserver | null = null

  readonly subscribe = (listener: () => void): (() => void) => {
    this.ensureObserver()
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  readonly getVersion = (): number => this.version

  private ensureObserver(): void {
    const canObserve = typeof document !== UNDEFINED && typeof MutationObserver !== UNDEFINED
    if (this.observer || !canObserve) return
    this.observer = new MutationObserver(() => this.bump())
    this.observer.observe(document.documentElement, {
      attributes: true,
      attributeFilter: ['class', 'style'],
    })
  }

  private bump(): void {
    this.version++
    this.listeners.forEach((listener) => listener())
  }
}

const store = new ThemeVersionStore()

export function useThemeVersion(): number {
  return useSyncExternalStore(store.subscribe, store.getVersion, () => SERVER_VERSION)
}

export function isDarkMode(): boolean {
  return typeof document !== UNDEFINED && document.documentElement.classList.contains('dark')
}
