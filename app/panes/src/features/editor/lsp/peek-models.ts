import { editor as monacoEditor, Uri } from 'monaco-editor/esm/vs/editor/editor.api.js'
import type * as Monaco from 'monaco-editor'
import { PREVIEW_ABSENT, readDocumentFromDisk, workspaceRef } from '@/lib/api/documents'
import { getEditorHost } from '@/features/editor/host/editor-host'
import { documentUri, refFromUri } from '../documents/document-ref'
import { langForUri } from '../lib/monaco-adapters'
import type { DaemonLocation } from './daemon-location'
import { toMonacoRange } from './lsp-to-monaco'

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
  return locations
    .filter((loc) => !isOutsideWorkspace(loc.filePath))
    .map((loc) => ({
      uri: Uri.parse(documentUri(workspaceRef(wsId, loc.filePath))),
      range: toMonacoRange(loc.range),
    }))
}

const peekModels = new Set<Monaco.editor.ITextModel>()

function isHeld(model: Monaco.editor.ITextModel): boolean {
  const ref = refFromUri(model.uri.toString())
  if (ref && getEditorHost()?.documents.has(documentUri(ref))) return true
  return monacoEditor.getEditors().some((e) => e.getModel() === model)
}

export async function ensurePreviewModels(locations: Monaco.languages.Location[]): Promise<void> {
  for (const model of peekModels) {
    if (!model.isDisposed() && !isHeld(model)) model.dispose()
  }
  peekModels.clear()
  const uris = new Set(locations.map((l) => l.uri.toString()))
  await Promise.all(
    [...uris].map(async (raw) => {
      const ref = refFromUri(raw)
      if (!ref || monacoEditor.getModel(Uri.parse(raw))) return
      const text = await readDocumentFromDisk(ref, PREVIEW_ABSENT)
      if (text === null || monacoEditor.getModel(Uri.parse(raw))) return
      const uri = documentUri(ref)
      peekModels.add(monacoEditor.createModel(text, langForUri(uri), Uri.parse(uri)))
    }),
  )
}
