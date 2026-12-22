import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { editor as monacoEditor, Uri } from 'monaco-editor/esm/vs/editor/editor.api.js'
import { MONACO_LOAD_MS, openTestDocument } from '@/__tests__/__fixtures__/editor/documents'
import { documentUri } from '@/features/editor/documents/registry/document-ref'
import { DocumentRegistry } from '@/features/editor/documents/registry/document-registry'
import type { DocumentListener } from '@/features/editor/documents/registry/document-listener'
import { loadEditorHost } from '@/features/editor/host/editor-host'
import {
  cancelPendingWrites,
  noteDocumentEdited,
  markDocumentClean,
  markDocumentDirty,
} from '@/features/editor/lib/buffer/buffer-save'
import { EDITOR_CREATE_OPTIONS, realModelApi } from '@/features/editor/lib/adapter/monaco-adapters'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { workspaceRef } from '@/lib/api/document/documents'

const DOC = workspaceRef('ws-reg', 'src/doc.ts')
const URI = documentUri(DOC)

function recordingListener() {
  return {
    becameDirty: vi.fn(markDocumentDirty),
    becameClean: vi.fn(markDocumentClean),
    contentChanged: vi.fn(noteDocumentEdited),
    opened: vi.fn(),
    released: vi.fn(cancelPendingWrites),
  } satisfies DocumentListener
}

let listener: ReturnType<typeof recordingListener>
let documents: DocumentRegistry

const live = () => monacoEditor.getModel(Uri.parse(URI))!

function edit(text: string, range = live().getFullModelRange().collapseToEnd()) {
  const model = live()
  model.pushStackElement()
  model.pushEditOperations([], [{ range, text }], () => null)
}

beforeEach(() => {
  resetWindowPaneStoreForTests()
  listener = recordingListener()
  documents = new DocumentRegistry(realModelApi(), listener)
})

afterEach(() => {
  documents.release(URI)
  document.body.replaceChildren()
})

describe('DocumentRegistry', () => {
  it('a burst of edits reports one dirty transition and no other store write', () => {
    windowPaneStore
      .getState()
      .bufferActions.openContent({ type: 'editor', doc: DOC, name: 'doc.ts' })
    documents.open(DOC, 'typescript', 'saved')
    const writes = vi.fn()
    const stop = windowPaneStore.subscribe(writes)

    for (let i = 0; i < 50; i++) edit(String(i % 10))

    stop()
    expect(listener.becameDirty).toHaveBeenCalledTimes(1)
    expect(listener.becameDirty).toHaveBeenCalledWith(URI)
    expect(listener.contentChanged).toHaveBeenCalledTimes(50)
    expect(writes).toHaveBeenCalledTimes(1)
  })

  it.each([
    [
      'undo back to the saved version',
      () => {
        edit(' one')
        edit(' two')
        live().undo()
        live().undo()
      },
    ],
    [
      'typing a character and deleting it',
      () => {
        edit('x')
        const end = live().getFullModelRange()
        edit('', end.setStartPosition(end.endLineNumber, end.endColumn - 1))
      },
    ],
  ])('%s marks the document clean', (_name, change) => {
    documents.open(DOC, 'typescript', 'saved')

    change()

    expect(live().getValue()).toBe('saved')
    expect(documents.isDirty(URI)).toBe(false)
    expect(listener.becameClean).toHaveBeenLastCalledWith(URI)
  })

  it('a save marks clean only if the model still holds what was written', () => {
    documents.open(DOC, 'typescript', 'v0')
    documents.replace(URI, 'v1')
    documents.markSaved(URI, 'v1')
    expect(documents.isDirty(URI)).toBe(false)

    documents.replace(URI, 'v2')
    documents.markSaved(URI, 'v1')

    expect(documents.isDirty(URI)).toBe(true)
    expect(documents.savedText(URI)).toBe('v1')
    expect(documents.text(URI)).toBe('v2')
  })

  it('applyExternal keeps the caret of every editor showing the model', () => {
    documents.open(DOC, 'typescript', 'line one\nline two\n')
    const model = live()
    const [a, b] = [0, 1].map(() =>
      monacoEditor.create(document.body.appendChild(document.createElement('div')), {
        ...EDITOR_CREATE_OPTIONS,
        model,
      }),
    )
    a.setPosition({ lineNumber: 2, column: 9 })
    b.setPosition({ lineNumber: 1, column: 3 })
    const heard = vi.fn()
    documents.onDidApplyExternal(URI, heard)

    documents.applyExternalSaved(URI, 'line one\nline 2\n')

    expect(a.getPosition()).toMatchObject({ lineNumber: 2, column: 7 })
    expect(b.getPosition()).toMatchObject({ lineNumber: 1, column: 3 })
    expect(heard).toHaveBeenCalledTimes(1)
    expect(documents.isDirty(URI)).toBe(false)
    expect(listener.becameDirty).not.toHaveBeenCalled()
    expect(listener.becameClean).not.toHaveBeenCalled()
    a.dispose()
    b.dispose()
  })

  it('disk text the document already holds changes nothing, so no listener hears it', () => {
    documents.open(DOC, 'typescript', 'same')
    const heard = vi.fn()
    documents.onDidApplyExternal(URI, heard)

    documents.applyExternalSaved(URI, 'same')

    expect(heard).not.toHaveBeenCalled()
    expect(listener.contentChanged).not.toHaveBeenCalled()
    documents.applyExternalSaved(URI, 'other')
    expect(heard).toHaveBeenCalledTimes(1)
  })

  it('the save mark moves on with every save and every open, so an older read is told apart', () => {
    expect(documents.saveMark(URI)).toBe(-1)
    documents.open(DOC, 'typescript', 'v0')
    const opened = documents.saveMark(URI)

    documents.markSaved(URI, 'v0')
    const saved = documents.saveMark(URI)
    documents.release(URI)
    documents.open(DOC, 'typescript', 'v0')

    expect(saved).not.toBe(opened)
    expect(documents.saveMark(URI)).not.toBe(saved)
    expect(documents.saveMark(URI)).not.toBe(opened)
  })

  it('tells the listener of a release while the model is still alive', () => {
    documents.open(DOC, 'plaintext', 'x')
    const model = live()
    let aliveWhenTold = false
    listener.released.mockImplementation(() => (aliveWhenTold = !model.isDisposed()))

    documents.release(URI)

    expect(aliveWhenTold).toBe(true)
    expect(model.isDisposed()).toBe(true)
  })

  it(
    'a document lives as long as its buffer, not its pane',
    async () => {
      const host = await loadEditorHost()
      const doc = workspaceRef('ws-reg', 'src/shared.ts')
      const uri = documentUri(doc)
      const { paneActions, bufferActions, activePaneId } = windowPaneStore.getState()
      const id = await openTestDocument(doc, 'shared')
      const other = paneActions.splitPane(activePaneId, 'horizontal')!
      bufferActions.openContent({ type: 'editor', doc, name: 'shared.ts' }, { paneId: other })

      paneActions.removeEditorTabFromPane(activePaneId, id)
      expect(host.documents.text(uri)).toBe('shared')

      paneActions.removeEditorTabFromPane(other, id)
      expect(host.documents.has(uri)).toBe(false)
      expect(monacoEditor.getModel(Uri.parse(uri))).toBeNull()
    },
    MONACO_LOAD_MS,
  )
})
