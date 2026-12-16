import type { ActiveEditorRegistry } from '@/features/editor/lib/active-editor-context'

export interface PaneEditorSatelliteDeps {
  registry: ActiveEditorRegistry
  readOnly?: boolean
  scrollable?: boolean
  isActiveSurface?: boolean
}
