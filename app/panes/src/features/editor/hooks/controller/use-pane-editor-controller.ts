import { useEffect, useRef } from 'react'
import { documentUri } from '@/features/editor/documents/registry/document-ref'
import { applyActiveBuffer } from '@/features/editor/lib/pane/pane-editor-controller'
import type { PaneEditorControllerDeps } from '@/features/editor/hooks/controller/pane-editor-controller-deps'

interface Disposable {
  dispose(): void
}

interface ControlledEditor {
  onDidChangeModelContent(cb: () => void): Disposable
  onDidChangeCursorSelection(cb: () => void): Disposable
}

class PaneEditorBinding<S> {
  private currentUri: string | null = null
  private readonly disposables: Disposable[] = []
  private stops: Array<() => void> = []
  private mounted: PaneEditorControllerDeps<S>

  constructor(
    private readonly paneId: string,
    private readonly latest: { current: PaneEditorControllerDeps<S> },
  ) {
    this.mounted = latest.current
  }

  attach(container: HTMLElement): () => void {
    const { store, mountPane, manager, onDidOpen } = this.mounted
    mountPane(container)
    this.followEditorChanges(manager.getRawEditor(this.paneId) as ControlledEditor | null)
    this.applySwitch()
    this.stops = [store.subscribe(this.applySwitch), onDidOpen(this.applySwitch)]
    return () => this.detach()
  }

  private followEditorChanges(editor: ControlledEditor | null): void {
    if (!editor) return
    const sync = () => this.latest.current.syncCursorAndSelection()
    this.disposables.push(
      editor.onDidChangeModelContent(sync),
      editor.onDidChangeCursorSelection(sync),
    )
  }

  private readonly applySwitch = (): void => {
    const { store, manager, registry } = this.mounted
    const buffer = this.latest.current.selectActiveBuffer(store.getState())
    const nextUri = buffer ? documentUri(buffer.doc) : null
    if (nextUri === this.currentUri) return
    const shown = buffer ? applyActiveBuffer({ manager, registry }, this.paneId, buffer) : undefined
    if (!shown && this.currentUri) registry.clearIfActive(this.paneId, this.currentUri)
    this.currentUri = shown ? nextUri : null
  }

  private detach(): void {
    const { unmountPane, registry } = this.mounted
    for (const stop of this.stops) stop()
    for (const d of this.disposables) d.dispose()
    unmountPane()
    registry.clear(this.paneId)
  }
}

export function usePaneEditorController<S>(
  paneId: string,
  containerRef: React.RefObject<HTMLElement | null>,
  deps: PaneEditorControllerDeps<S>,
): void {
  const depsRef = useRef(deps)
  depsRef.current = deps

  useEffect(() => {
    const container = containerRef.current
    if (!container) return
    return new PaneEditorBinding(paneId, depsRef).attach(container)
  }, [paneId, containerRef])
}
