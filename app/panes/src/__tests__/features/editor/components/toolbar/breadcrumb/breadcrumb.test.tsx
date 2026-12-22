import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import Breadcrumb from '@/features/editor/components/toolbar/breadcrumb/breadcrumb'
import { fetchFileTree } from '@/features/files/lib/file-tree-api'
import { openDocument } from '@/features/editor/documents/open/open-document'
import { workspaceRef, type DocumentRef } from '@/lib/api/document/documents'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { setActiveWorkspaceId } from '@/features/workspace/stores/registry/workspace-store-registry'

vi.mock('@/features/editor/documents/open/open-document', async (importOriginal) => ({
  ...(await importOriginal<object>()),
  openDocument: vi.fn(() => Promise.resolve(null)),
}))
vi.mock('@/features/files/lib/file-tree-api', async (importOriginal) => ({
  ...(await importOriginal<object>()),
  fetchFileTree: vi.fn(() => Promise.resolve([])),
}))

function renderBuffer(doc: DocumentRef) {
  const bufferId = windowPaneStore.getState().bufferActions.openContent({
    type: 'editor',
    doc,
    name: doc.path.split('/').pop()!,
  })
  render(<Breadcrumb bufferId={bufferId} />)
}

function renderForeignBuffer(path: string) {
  setActiveWorkspaceId('ws-a')
  renderBuffer(workspaceRef('ws-b', path))
}

beforeEach(() => {
  resetWindowPaneStoreForTests()
  vi.clearAllMocks()
})
afterEach(() => {
  cleanup()
  setActiveWorkspaceId(null)
})

describe('Breadcrumb acts on its own buffer’s workspace', () => {
  it.each([
    [
      'the file segment opens in the buffer’s workspace, not the active one',
      'README.md',
      () =>
        expect(openDocument).toHaveBeenCalledWith(workspaceRef('ws-b', 'docs/README.md'), {
          preview: true,
        }),
    ],
    [
      'a directory segment lists the buffer’s workspace',
      'docs',
      () => expect(fetchFileTree).toHaveBeenCalledWith('ws-b', 'docs'),
    ],
  ])('%s', async (_label, segment, expectActed) => {
    renderForeignBuffer('docs/README.md')

    fireEvent.click(screen.getByRole('button', { name: segment }))

    await waitFor(expectActed)
  })

  it('Preview opens the preview in the buffer’s workspace', () => {
    renderForeignBuffer('docs/README.md')

    fireEvent.click(screen.getByRole('button', { name: 'Preview' }))

    const preview = windowPaneStore.getState().buffers.find((b) => b.type === 'markdownPreview')
    expect(preview).toMatchObject({
      workspaceId: 'ws-b',
      source: workspaceRef('ws-b', 'docs/README.md'),
    })
  })
})

describe('Breadcrumb of a host document', () => {
  it('shows its path as plain segments', () => {
    renderBuffer({ authority: 'host', path: '/tmp/notes/a.md' })

    expect(screen.getByText('notes')).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'notes' })).toBeNull()
  })

  it('previews it as a host document', () => {
    renderBuffer({ authority: 'host', path: '/tmp/notes/a.md' })

    fireEvent.click(screen.getByRole('button', { name: 'Preview' }))

    const preview = windowPaneStore.getState().buffers.find((b) => b.type === 'markdownPreview')
    expect(preview).toMatchObject({
      workspaceId: '',
      source: { authority: 'host', path: '/tmp/notes/a.md' },
    })
  })
})
