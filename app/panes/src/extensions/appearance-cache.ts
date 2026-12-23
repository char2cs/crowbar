import { createStore } from 'zustand'

export interface AppearanceCache {
  adopt(theme: { themeId: string; themeType: 'dark' | 'light' }): void
}

const bound = createStore<{ cache: AppearanceCache | null }>()(() => ({ cache: null }))

export function bindAppearanceCache(cache: AppearanceCache): void {
  bound.setState({ cache })
}

export function appearanceCache(): AppearanceCache {
  const { cache } = bound.getState()
  if (!cache) throw new Error('core is not bound: no appearance cache')
  return cache
}
