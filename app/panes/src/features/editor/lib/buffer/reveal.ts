import type * as Monaco from 'monaco-editor'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { isEditorContent } from '@/features/panes/types/content/pane-content'
import { documentRefOf, documentUri } from '@/features/editor/documents/document-ref'
import { openDocument } from '@/features/editor/documents/open/open-document'
import type { RevealTarget } from '@/features/editor/lib/buffer/reveal-target'
import type { ActiveEditorContext } from '@/features/editor/lib/active-editor/active-editor-context'
import { activeEditors } from '@/features/editor/lib/active-editor/active-editor-registry'

type CodeEditor = Monaco.editor.ICodeEditor

function selectAt(editor: CodeEditor, position: { lineNumber: number; column: number }): void {
  editor.setSelection({
    startLineNumber: position.lineNumber,
    startColumn: position.column,
    endLineNumber: position.lineNumber,
    endColumn: position.column,
  })
  editor.revealPositionInCenterIfOutsideViewport(position)
}

function placeCursor(editor: CodeEditor, target: RevealTarget): void {
  const { position } = target
  if (position) selectAt(editor, { lineNumber: position.line + 1, column: position.character + 1 })
  editor.focus()
}

interface PlacementRequest {
  paneId: string
  uri: string
  bufferId: string
  target: RevealTarget
}

class PlacementWatch {
  private readonly cleanups: Array<() => void> = []
  private settled = false

  constructor(
    private readonly request: PlacementRequest,
    private readonly resolve: (editor: CodeEditor | null) => void,
  ) {}

  start(): void {
    this.own(activeEditors.subscribe(this.request.paneId, (ctx) => this.onContext(ctx)))
    if (this.abandoned()) this.settle(null)
    this.own(windowPaneStore.subscribe(() => this.settleIfAbandoned()))
  }

  private onContext(ctx: ActiveEditorContext | undefined): void {
    const showsRequestedBuffer = ctx?.uri === this.request.uri && Boolean(ctx.editor)
    if (this.settled || !showsRequestedBuffer) return
    const editor = ctx?.editor as CodeEditor
    placeCursor(editor, this.request.target)
    this.settle(editor)
  }

  private own(cleanup: () => void): void {
    if (this.settled) {
      cleanup()
      return
    }
    this.cleanups.push(cleanup)
  }

  private settleIfAbandoned(): void {
    if (this.abandoned()) this.settle(null)
  }

  private abandoned(): boolean {
    const { paneId, bufferId } = this.request
    const state = windowPaneStore.getState()
    const bufferClosed = !state.buffers.some((b) => b.id === bufferId)
    return bufferClosed || state.panes[paneId]?.activeEditorTabId !== bufferId
  }

  private settle(editor: CodeEditor | null): void {
    if (this.settled) return
    this.settled = true
    for (const cleanup of this.cleanups) cleanup()
    this.resolve(editor)
  }
}

function placeWhenShown(request: PlacementRequest): Promise<CodeEditor | null> {
  return new Promise((resolve) => new PlacementWatch(request, resolve).start())
}

export async function revealInEditor(target: RevealTarget): Promise<CodeEditor | null> {
  const { paneId: into, onRefused, beforeShow } = target
  const bufferId = await openDocument(target.doc, { paneId: into, onRefused, beforeShow })
  if (!bufferId) return null
  const state = windowPaneStore.getState()
  const buffer = state.buffers.find((b) => b.id === bufferId)
  if (!buffer || !isEditorContent(buffer)) return null
  const paneId = state.panes[state.activePaneId]?.editorTabIds.includes(bufferId)
    ? state.activePaneId
    : (state.paneActions.getPaneByEditorTabId(bufferId)?.id ?? state.activePaneId)
  return placeWhenShown({ paneId, uri: documentUri(documentRefOf(buffer)), bufferId, target })
}
