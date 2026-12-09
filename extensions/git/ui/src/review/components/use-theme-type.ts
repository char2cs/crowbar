import { useSyncExternalStore } from 'react'

const THEME_TYPE_PROPERTY = '--theme-type'

type ThemeType = 'dark' | 'light'

const DARK: ThemeType = 'dark'
const LIGHT: ThemeType = 'light'

function subscribe(listener: () => void): () => void {
  const observer = new MutationObserver(listener)
  observer.observe(document.documentElement, { attributes: true, attributeFilter: ['style'] })
  return () => observer.disconnect()
}

function read(): ThemeType {
  const published = document.documentElement.style.getPropertyValue(THEME_TYPE_PROPERTY)
  return published.trim() === DARK ? DARK : LIGHT
}

export function useThemeType(): ThemeType {
  return useSyncExternalStore(subscribe, read)
}
