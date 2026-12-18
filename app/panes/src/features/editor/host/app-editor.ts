import { installPreviewOpener } from '@/features/editor/documents/open/open-preview'
import type { DocumentRegistry } from '@/features/editor/documents/registry/document-registry'
import type { DocumentRef } from '@/lib/api/document/documents'
import { installEditorHostBuild, type EditorHost } from './editor-host'

const load = () =>
  Promise.all([
    import('@/features/editor/lib/adapter/monaco-adapters'),
    import('@/features/editor/lib/buffer/buffer-save'),
    import('@/features/editor/documents/model/document-lsp'),
    import('monaco-editor/esm/vs/editor/editor.api.js'),
    import('@/features/editor/documents/registry/document-registry'),
    import('@/features/editor/lib/pane/editor-manager'),
  ])

type Loaded = Awaited<ReturnType<typeof load>>
type Released = (uri: string) => void

function attachLsp([, , lsp, monaco]: Loaded) {
  return (uri: string, ref: DocumentRef) => {
    const model = monaco.editor.getModel(monaco.Uri.parse(uri))
    if (model) lsp.attachDocumentLsp(ref, model)
  }
}

function releaseWith([, save]: Loaded, released: Released) {
  return (uri: string) => {
    save.cancelPendingWrites(uri)
    released(uri)
  }
}

function registryOver(loaded: Loaded, released: Released): DocumentRegistry {
  const [adapters, save, , , registry] = loaded
  return new registry.DocumentRegistry(adapters.realModelApi(), {
    becameDirty: save.markDocumentDirty,
    becameClean: save.markDocumentClean,
    contentChanged: save.noteDocumentEdited,
    opened: attachLsp(loaded),
    released: releaseWith(loaded, released),
  })
}

async function buildHost(released: Released): Promise<EditorHost> {
  const loaded = await load()
  const [adapters, , , , , manager] = loaded
  const documents = registryOver(loaded, released)
  const editors = adapters.realEditorApi(adapters.EDITOR_CREATE_OPTIONS)
  return {
    manager: new manager.EditorManager(editors, documents),
    documents,
    languageOf: adapters.langForUri,
  }
}

async function openAsPreview(doc: DocumentRef): Promise<void> {
  const { openDocument } = await import('@/features/editor/documents/open/open-document')
  await openDocument(doc, { preview: true })
}

export function installAppEditor(): void {
  installEditorHostBuild(buildHost)
  installPreviewOpener(openAsPreview)
}
