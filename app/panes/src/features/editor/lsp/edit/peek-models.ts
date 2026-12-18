import { editor as monacoEditor, Uri } from 'monaco-editor/esm/vs/editor/editor.api.js'
import type * as Monaco from 'monaco-editor'
import { PREVIEW_ABSENT, readDocumentFromDisk, workspaceRef } from '@/lib/api/document/documents'
import { getEditorHost } from '@/features/editor/host/editor-host'
import { documentUri, refFromUri } from '@/features/editor/documents/registry/document-ref'
import { langForUri } from '@/features/editor/lib/adapter/monaco-adapters'
import type { DaemonLocation } from '../client/daemon-location'
import { toMonacoRange } from '../convert/lsp-to-monaco'

export function isOutsideWorkspace(path: string): boolean {
  return /^([A-Za-z]:)?[\\/]/.test(path)
}

export function modelFor(wsId: string, path: string): Monaco.editor.ITextModel | null {
  return monacoEditor.getModel(Uri.parse(documentUri(workspaceRef(wsId, path))))
}

export function toMonacoLocations(
  wsId: string,
  locations: DaemonLocation[],
): Monaco.languages.Location[] {
  return locations.flatMap((loc) =>
    isOutsideWorkspace(loc.filePath)
      ? []
      : [
          {
            uri: Uri.parse(documentUri(workspaceRef(wsId, loc.filePath))),
            range: toMonacoRange(loc.range),
          },
        ],
  )
}

function isHeld(model: Monaco.editor.ITextModel): boolean {
  const ref = refFromUri(model.uri.toString())
  if (ref && getEditorHost()?.documents.has(documentUri(ref))) return true
  return monacoEditor.getEditors().some((e) => e.getModel() === model)
}

class PreviewModels {
  private readonly models = new Set<Monaco.editor.ITextModel>()

  async ensure(locations: Monaco.languages.Location[]): Promise<void> {
    for (const model of this.models) {
      if (!model.isDisposed() && !isHeld(model)) model.dispose()
    }
    this.models.clear()
    const uris = new Set(locations.map((l) => l.uri.toString()))
    await Promise.all(
      [...uris].map(async (raw) => {
        const ref = refFromUri(raw)
        if (!ref || monacoEditor.getModel(Uri.parse(raw))) return
        const text = await readDocumentFromDisk(ref, PREVIEW_ABSENT)
        if (text === null || monacoEditor.getModel(Uri.parse(raw))) return
        const uri = documentUri(ref)
        this.models.add(monacoEditor.createModel(text, langForUri(uri), Uri.parse(uri)))
      }),
    )
  }
}

const previewModels = new PreviewModels()

export function ensurePreviewModels(locations: Monaco.languages.Location[]): Promise<void> {
  return previewModels.ensure(locations)
}
