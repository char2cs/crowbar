import { afterEach, describe, expect, it } from 'vitest'
import { act, renderHook } from '@testing-library/react'
import { editor as monacoEditor, Uri } from 'monaco-editor/esm/vs/editor/editor.api.js'
import { MONACO_LOAD_MS, openTestDocument } from '@/__tests__/__fixtures__/editor/documents'
import { loadEditorHost, type EditorHost } from '@/features/editor/host/editor-host'
import { activeEditors } from '@/features/editor/lib/active/active-editor-registry'
import { documentRefOf, documentUri } from '@/features/editor/documents/registry/document-ref'
import { openUntitledDocument } from '@/features/editor/documents/open/open-document'
import { workspaceRef } from '@/lib/api/document/documents'
import { applyActiveBuffer } from '@/features/editor/lib/pane/pane-editor-controller'
import { usePaneEditorSatellites } from '@/features/editor/hooks/controller/use-pane-editor-satellites'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'

const PATH = 'main.zig'
const A = documentUri(workspaceRef('ws-a', PATH))

async function openSamePathInTwoWorkspaces() {
  resetWindowPaneStoreForTests()
  const a = await openTestDocument(workspaceRef('ws-a', PATH), 'AAAA')
  const b = await openTestDocument(workspaceRef('ws-b', PATH), 'BBBB')
  return { a, b, paneId: windowPaneStore.getState().activePaneId }
}

function overrideLanguage(bufferId: string, languageOverride: string) {
  act(() =>
    windowPaneStore.setState((state) => ({
      buffers: state.buffers.map((buf) =>
        buf.id === bufferId && buf.type === 'editor' ? { ...buf, languageOverride } : buf,
      ),
    })),
  )
}

function activate(paneId: string, bufferId: string) {
  act(() => windowPaneStore.getState().paneActions.activateEditorTabInPane(paneId, bufferId))
}

function showActive(host: EditorHost, paneId: string) {
  const state = windowPaneStore.getState()
  const id = state.panes[paneId]?.activeEditorTabId
  const buffer = state.buffers.find((b) => b.id === id)
  if (!buffer || buffer.type !== 'editor') return
  applyActiveBuffer({ manager: host.manager, registry: activeEditors }, paneId, {
    doc: documentRefOf(buffer),
  })
}

const cleanups: Array<() => void> = []
afterEach(() => {
  for (const undo of cleanups.splice(0).reverse()) undo()
})

async function mountPane() {
  const fixture = await openSamePathInTwoWorkspaces()
  const host = await loadEditorHost()
  const container = document.body.appendChild(document.createElement('div'))
  host.manager.mountPane(fixture.paneId, container)
  cleanups.push(() => {
    host.manager.unmountPane(fixture.paneId)
    activeEditors.clear(fixture.paneId)
    container.remove()
  })
  const satellites = () => {
    const view = renderHook(() =>
      usePaneEditorSatellites(fixture.paneId, { registry: activeEditors }),
    )
    cleanups.push(view.unmount)
  }
  return { ...fixture, host, satellites }
}

describe('usePaneEditorSatellites model language', () => {
  it(
    'the bound model keeps its own language while the active tab overrides another’s',
    async () => {
      const { a, b, paneId, host, satellites } = await mountPane()
      activate(paneId, a)
      showActive(host, paneId)
      activate(paneId, b)
      overrideLanguage(b, 'gitignore')

      satellites()

      expect(monacoEditor.getModel(Uri.parse(A))?.getLanguageId()).toBe('zig')
    },
    MONACO_LOAD_MS,
  )

  it(
    'an untitled buffer’s chosen language reaches its model',
    async () => {
      const { paneId, host, satellites } = await mountPane()
      const untitled = await openUntitledDocument('ws-a', paneId)
      showActive(host, paneId)
      satellites()

      overrideLanguage(untitled, 'gitignore')

      const uri = documentUri(workspaceRef('ws-a', 'untitled:Untitled-1'))
      expect(monacoEditor.getModel(Uri.parse(uri))?.getLanguageId()).toBe('gitignore')
    },
    MONACO_LOAD_MS,
  )
})
