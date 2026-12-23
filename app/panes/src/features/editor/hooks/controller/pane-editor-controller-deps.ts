import type { StoreApi } from 'zustand'
import type { ActiveBufferInfo } from '@/features/editor/lib/active-editor/active-buffer-info'
import type { PaneSwitchManager } from '@/features/editor/lib/pane/pane-switch-manager'
import type { ActiveEditorRegistry } from '@/features/editor/lib/active-editor/active-editor-registry'

type SubscribableStore<S> = Pick<StoreApi<S>, 'getState' | 'subscribe'>

export interface PaneEditorControllerDeps<S> {
  store: SubscribableStore<S>
  selectActiveBuffer(state: S): ActiveBufferInfo | null
  manager: PaneSwitchManager
  registry: ActiveEditorRegistry
  onDidOpen(listener: (uri: string) => void): () => void
  mountPane(container: HTMLElement): void
  unmountPane(): void
  syncCursorAndSelection(): void
}
