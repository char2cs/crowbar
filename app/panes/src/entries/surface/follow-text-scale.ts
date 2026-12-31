import type { PaneClient } from '@/sdk/pane/pane-client'
import { TEXT_SCALE } from '@/features/settings/lib/appearance/text-scale'
import { useZoomStore } from '@/features/window/stores/viewport/zoom-store'
import { isPhone } from '@/lib/shell/platform'

const SCALE_TOKEN = 'app-ui-scale'
const FIRST_ACCESSIBILITY_SCALE = 28 / 17

export function followTextScale(client: Pick<PaneClient, 'onTheme'>): () => void {
  return client.onTheme(({ [SCALE_TOKEN]: scale }) => {
    if (!isPhone() || !scale) return
    const root = document.documentElement
    const times = Number(scale)
    root.style.setProperty(TEXT_SCALE, scale)
    root.toggleAttribute('data-large-text', times >= FIRST_ACCESSIBILITY_SCALE)
    useZoomStore.getState().actions.setEditorZoomLevel(times)
  })
}
