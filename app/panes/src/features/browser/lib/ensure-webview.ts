import { report } from '@/lib/errors/report'
import { browserApi } from '@/lib/browser/browser-bridge'
import type { BrowserRect } from '@/lib/browser/browser-rect'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { useWebviewRegistryStore } from '@/features/browser/stores/webview-registry-store'

export function ensureWebview(bufferId: string, rect: BrowserRect): Promise<unknown> | undefined {
  const existing = useWebviewRegistryStore.getState().get(bufferId)
  if (existing) return existing
  const buffer = windowPaneStore.getState().bufferActions.getBufferById(bufferId)
  if (buffer?.type !== 'browser' || buffer.url === '') return undefined
  const zoom = useSettingsStore.getState().settings.browserZoom / 100
  const created = browserApi.open(bufferId, buffer.url, rect, zoom, 'visible')
  useWebviewRegistryStore.getState().register(bufferId, created)
  void created.catch((err: unknown) => report(err, { action: 'Open the page' }))
  return created
}
