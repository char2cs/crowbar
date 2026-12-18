import { isDesktopApp, tauriInvoke } from '@/lib/tauri-runtime'

export async function setMacOSWindowAppearance(themeType: string): Promise<void> {
  if (!isDesktopApp()) return
  await tauriInvoke('set_vibrancy_appearance', { dark: themeType === 'dark' })
}
