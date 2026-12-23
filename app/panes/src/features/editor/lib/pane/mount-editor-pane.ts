import type * as Monaco from 'monaco-editor'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import type { EditorHost } from '@/features/editor/host/editor-host'
import { defineMonacoTheme } from '@/features/editor/monaco/theme/define-theme'
import { observePaneLayout } from './observe-pane-layout'
import { trackSelectionDrag } from '../selection/track-selection-drag'

const DEFAULT_THEME = 'crowbar-dark'

interface PaneMount {
  manager: EditorHost['manager']
  paneId: string
  container: HTMLElement
  onSelectionRelease: () => void
}

export function mountEditorPane({
  manager,
  paneId,
  container,
  onSelectionRelease,
}: PaneMount): () => void {
  manager.mountPane(paneId, container)
  const raw = manager.getRawEditor(paneId) as Monaco.editor.IStandaloneCodeEditor | null
  const theme = useSettingsStore.getState().settings.theme || DEFAULT_THEME
  raw?.updateOptions({ theme: defineMonacoTheme(theme) })

  const stopLayout = observePaneLayout(() => manager.layoutPane(paneId), container)
  const stopDrag = trackSelectionDrag(container, onSelectionRelease)
  return () => {
    stopLayout()
    stopDrag()
  }
}
