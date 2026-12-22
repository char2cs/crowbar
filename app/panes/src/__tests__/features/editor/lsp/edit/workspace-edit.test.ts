import { beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'

const { readDocument, writeDocument } = vi.hoisted(() => ({
  readDocument: vi.fn(),
  writeDocument: vi.fn(),
}))
vi.mock('@/lib/api/document/documents', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/api/document/documents')>()),
  readDocument,
  writeDocument,
}))

import { MONACO_LOAD_MS } from '@/__tests__/__fixtures__/editor/documents'
import { workspaceRef, type DocumentRef } from '@/lib/api/document/documents'
import { documentText } from '@/features/editor/documents/model/document-text'
import { findDocumentBuffer, openDocument } from '@/features/editor/documents/open/open-document'
import { loadEditorHost } from '@/features/editor/host/editor-host'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import {
  applyTextEditsToContent,
  applyWorkspaceEdit,
} from '@/features/editor/lsp/edit/workspace-edit'

const pos = (line: number, character: number) => ({ line, character })
const edit = (
  start: { line: number; character: number },
  end: { line: number; character: number },
  newText: string,
) => ({ range: { start, end }, newText })

describe('applyTextEditsToContent', () => {
  it.each([
    [
      'converts LSP positions into string offsets',
      'one\ntwo\nthree',
      [edit(pos(1, 2), pos(1, 3), 'X')],
      'one\ntwX\nthree',
    ],
    [
      'clamps a position past the document',
      'one\ntwo',
      [edit(pos(1, 50), pos(10, 5), '!')],
      'one\ntwo!',
    ],
    [
      'clamps a position before the document',
      'one\ntwo',
      [edit(pos(-1, -3), pos(-1, -3), '>')],
      '>one\ntwo',
    ],
    [
      'applies text edits from bottom to top',
      'const one = 1;\nconst two = 2;',
      [edit(pos(0, 6), pos(0, 9), 'first'), edit(pos(1, 6), pos(1, 9), 'second')],
      'const first = 1;\nconst second = 2;',
    ],
    [
      'applies same-line text edits using original document offsets',
      '0123456789',
      [edit(pos(0, 2), pos(0, 4), 'AA'), edit(pos(0, 6), pos(0, 8), 'BB')],
      '01AA45BB89',
    ],
  ])('%s', (_name, content, edits, expected) => {
    expect(applyTextEditsToContent(content, edits)).toBe(expected)
  })
})

describe('applyWorkspaceEdit', () => {
  beforeAll(() => loadEditorHost(), MONACO_LOAD_MS)

  const PATH = '/repo/src/a.ts'
  const rename = { changes: { [`file://${PATH}`]: [edit(pos(0, 6), pos(0, 9), 'uno')] } }
  const helloEdit = {
    changes: { 'file:///tmp/hello%20world.ts': [edit(pos(0, 0), pos(0, 1), 'b')] },
  }
  const mergedEdit = {
    changes: { 'file:///tmp/a.ts': [edit(pos(0, 0), pos(0, 0), 'a')] },
    documentChanges: [
      { textDocument: { uri: 'file:///tmp/a.ts' }, edits: [edit(pos(1, 0), pos(1, 0), 'b')] },
    ],
  }

  async function open(workspaceId: string, text: string): Promise<DocumentRef> {
    const ref = workspaceRef(workspaceId, PATH)
    readDocument.mockResolvedValueOnce({ ref, text })
    await openDocument(ref)
    return ref
  }

  beforeEach(() => {
    resetWindowPaneStoreForTests()
    readDocument.mockReset()
    writeDocument.mockReset().mockResolvedValue(undefined)
  })

  it('edits an open document in place and leaves it dirty', async () => {
    const ref = await open('ws-1', 'const one = 1')

    await applyWorkspaceEdit(rename, 'ws-1')

    expect(documentText(ref)).toBe('const uno = 1')
    expect(findDocumentBuffer(ref)?.isDirty).toBe(true)
    expect(writeDocument).not.toHaveBeenCalled()
  })

  it('writes a closed file in its own workspace', async () => {
    readDocument.mockResolvedValueOnce({ ref: workspaceRef('ws-1', PATH), text: 'const one = 1' })

    await expect(applyWorkspaceEdit(rename, 'ws-1')).resolves.toEqual({ editedFiles: 1 })

    expect(readDocument).toHaveBeenCalledWith(workspaceRef('ws-1', PATH))
    expect(writeDocument).toHaveBeenCalledWith(workspaceRef('ws-1', PATH), 'const uno = 1')
  })

  it("leaves another workspace's buffer for the same path untouched", async () => {
    const sibling = await open('ws-2', 'const one = 1')
    readDocument.mockResolvedValueOnce({ ref: workspaceRef('ws-1', PATH), text: 'const one = 1' })

    await applyWorkspaceEdit(rename, 'ws-1')

    expect(documentText(sibling)).toBe('const one = 1')
    expect(findDocumentBuffer(sibling)?.isDirty).toBe(false)
    expect(writeDocument).toHaveBeenCalledWith(workspaceRef('ws-1', PATH), 'const uno = 1')
  })

  it('decodes a file URI into the filesystem path it writes', async () => {
    const path = '/tmp/hello world.ts'
    readDocument.mockResolvedValueOnce({ ref: workspaceRef('ws-1', path), text: 'a' })

    await applyWorkspaceEdit(helloEdit, 'ws-1')

    expect(writeDocument).toHaveBeenCalledWith(workspaceRef('ws-1', path), 'b')
  })

  it('merges edits from changes and documentChanges into one write per file', async () => {
    readDocument.mockResolvedValueOnce({ ref: workspaceRef('ws-1', '/tmp/a.ts'), text: 'x\ny' })

    await expect(applyWorkspaceEdit(mergedEdit, 'ws-1')).resolves.toEqual({ editedFiles: 1 })

    expect(writeDocument).toHaveBeenCalledWith(workspaceRef('ws-1', '/tmp/a.ts'), 'ax\nby')
  })
})
