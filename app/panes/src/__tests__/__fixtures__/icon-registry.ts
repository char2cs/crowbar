import { iconThemeRegistry } from '@/extensions/icon-themes/icon-theme-registry'

export function nextRegistryChange(): Promise<void> {
  return new Promise((resolve) => {
    const stop = iconThemeRegistry.onRegistryChange(() => {
      stop()
      resolve()
    })
  })
}
