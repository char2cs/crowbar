import { editor as monacoEditor } from 'monaco-editor/esm/vs/editor/editor.api.js'
import type * as Monaco from 'monaco-editor'
import type { DocumentRef } from '@/lib/api/document/documents'
import { isHomeWorkspace } from '@/lib/workspace/scope/workspace-scope-url'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { WindowPaneState } from '@/features/panes/stores/window-pane-state'
import { isEditorContent } from '@/features/panes/types/content/pane-content'
import { scheduleIdleTask } from '@/features/editor/lib/selection/idle-task'
import { LSP_MARKER_OWNER, LspClient } from '@/features/editor/lsp/client/lsp-client'
import type { LspDiagnostic } from '@/features/editor/lsp/convert/lsp-diagnostic'
import { pathsMatch, toMonacoMarker } from '@/features/editor/monaco/editor-conversions'
import { getLanguageIdFromPath } from '@/features/editor/lib/grammar/language-id'
import {
  documentRefOf,
  HOST_AUTHORITY,
  isUntitledRef,
  sameDocument,
} from '@/features/editor/documents/registry/document-ref'

const DEFAULT_LANGUAGE = 'plaintext'

function pickedLanguage(state: WindowPaneState, ref: DocumentRef): string | null | undefined {
  const buffer = state.buffers.find(
    (b) => isEditorContent(b) && sameDocument(documentRefOf(b), ref),
  )
  if (!buffer || !isEditorContent(buffer)) return undefined
  return buffer.languageOverride ?? null
}

class LspDocumentSession {
  private readonly client = LspClient.getInstance()
  private readonly byPath: string
  private readonly stops: Array<() => void> = []
  private language: string
  private opened = false
  private pending: ReturnType<typeof scheduleIdleTask> | null = null

  constructor(
    private readonly ref: DocumentRef,
    private readonly workspaceId: string,
    private readonly path: string,
    private readonly model: Monaco.editor.ITextModel,
  ) {
    this.byPath = getLanguageIdFromPath(path) ?? DEFAULT_LANGUAGE
    this.language = pickedLanguage(windowPaneStore.getState(), ref) || this.byPath
  }

  start(): void {
    const { client, model, workspaceId } = this
    this.stops.push(
      client.onDiagnosticsUpdate(workspaceId, (filePath, diagnostics) =>
        this.showDiagnostics(filePath, diagnostics),
      ),
    )
    this.open()
    const changes = model.onDidChangeContent(() => this.forwardChange())
    this.stops.push(
      () => changes.dispose(),
      windowPaneStore.subscribe((state) => this.followLanguage(state)),
    )
    const gone = model.onWillDispose(() => {
      gone.dispose()
      this.teardown()
    })
  }

  private read(): string | null {
    return this.model.isDisposed() ? null : this.model.getValue()
  }

  private open(): void {
    this.pending = scheduleIdleTask(() => {
      this.pending = null
      this.opened = true
      void this.client.documentOpen(this.workspaceId, this.path, () => this.read(), this.language)
    })
  }

  private close(): void {
    this.pending?.cancel()
    this.pending = null
    if (this.opened) void this.client.documentClose(this.workspaceId, this.path)
    this.opened = false
  }

  private showDiagnostics(filePath: string, diagnostics: LspDiagnostic[]): void {
    if (!pathsMatch(filePath, this.path) || this.model.isDisposed()) return
    monacoEditor.setModelMarkers(this.model, LSP_MARKER_OWNER, diagnostics.map(toMonacoMarker))
  }

  private forwardChange(): void {
    if (!this.opened) return
    this.client.scheduleChange(this.workspaceId, this.path, () => this.read())
  }

  private followLanguage(state: WindowPaneState): void {
    const picked = pickedLanguage(state, this.ref)
    const nextLanguage = picked || this.byPath
    const unchanged = picked === undefined || nextLanguage === this.language
    if (unchanged) return
    this.language = nextLanguage
    this.close()
    this.open()
  }

  private teardown(): void {
    this.close()
    for (const stop of this.stops) stop()
    monacoEditor.setModelMarkers(this.model, LSP_MARKER_OWNER, [])
  }
}

export function attachDocumentLsp(ref: DocumentRef, model: Monaco.editor.ITextModel): void {
  if (ref.authority === HOST_AUTHORITY || isUntitledRef(ref)) return
  const { workspaceId, path } = ref
  if (isHomeWorkspace(workspaceId)) return
  new LspDocumentSession(ref, workspaceId, path, model).start()
}
