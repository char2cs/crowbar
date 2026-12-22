import { renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { documentUri } from '@/features/editor/documents/registry/document-ref'
import { useRichEditorBindings } from '@/features/editor/markdown/plate/edit/use-rich-editor-bindings'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import type { EditorContent } from '@/features/panes/types/editor/editor-content'
import { workspaceRef } from '@/lib/api/document/documents'

const workspaceBuffer: EditorContent = {
  id: 'b1',
  type: 'editor',
  authority: 'workspace',
  workspaceId: 'ws-1',
  path: 'a.md',
  name: 'a.md',
  isDirty: false,
  isVirtual: false,
}

const DOC = workspaceRef('ws-1', 'a.md')

beforeEach(() => resetWindowPaneStoreForTests())

function bindingsFor(buffer: EditorContent) {
  windowPaneStore.setState({ buffers: [buffer] })
  return renderHook(() => useRichEditorBindings('b1', DOC)).result.current
}

describe('useRichEditorBindings', () => {
  it.each([
    ['a workspace file', workspaceBuffer, 'ws-1', true],
    ['a host file', { ...workspaceBuffer, authority: 'host' } as EditorContent, null, true],
    ['a virtual buffer', { ...workspaceBuffer, isVirtual: true }, 'ws-1', false],
  ])('binds %s', (_name, buffer, linkWorkspace, hasAsset) => {
    const bindings = bindingsFor(buffer)

    expect(bindings.scrollKey).toBe('b1')
    expect(bindings.linkWorkspace).toBe(linkWorkspace)
    expect(bindings.asset !== null).toBe(hasAsset)
    expect(bindings.readOnly).toBe(false)
  })

  it('points the asset at the buffer document', () => {
    const bindings = bindingsFor(workspaceBuffer)
    const { asset } = bindings
    expect(asset !== null && 'doc' in asset && documentUri(asset.doc)).toBe(documentUri(DOC))
  })

  it('has nothing to write or follow without a document', () => {
    windowPaneStore.setState({ buffers: [workspaceBuffer] })
    const { result } = renderHook(() => useRichEditorBindings('b1', null))

    expect(result.current.write).toBeNull()
    expect(result.current.holdPending(() => {})).toBeTypeOf('function')
    expect(result.current.followExternal?.(() => {})).toBeTypeOf('function')
  })
})
