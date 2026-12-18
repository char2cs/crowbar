import type { ActiveEditorRegistry } from '@/features/editor/lib/active/active-editor-registry'

export interface PaneEditorSatelliteDeps {
  registry: ActiveEditorRegistry
  readOnly?: boolean
  scrollable?: boolean
  isActiveSurface?: boolean
}
