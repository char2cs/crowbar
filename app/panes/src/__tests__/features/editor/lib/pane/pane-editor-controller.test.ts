import { beforeEach, describe, expect, it, vi } from 'vitest'
import { applyActiveBuffer } from '@/features/editor/lib/pane/pane-editor-controller'
import type { PaneSwitchManager } from '@/features/editor/lib/pane/pane-switch-manager'
import type { ActiveEditorRegistry } from '@/features/editor/lib/active-editor/active-editor-registry'
import { documentUri } from '@/features/editor/documents/document-ref'
import { workspaceRef } from '@/lib/api/document/documents'

function fakeManager(closed?: string) {
  let currentUri: string | null = null
  const models = new Map<string, { uri: string; getValue: () => string }>()
  const editor = { getModel: () => (currentUri ? (models.get(currentUri) ?? null) : null) }
  const showBuffer = (_paneId: string, uri: string) => {
    const isClosed = uri === closed
    if (!isClosed && !models.has(uri)) models.set(uri, { uri, getValue: () => '' })
    currentUri = isClosed ? null : uri
    return !isClosed
  }
  const manager: PaneSwitchManager & { editor: typeof editor } = {
    editor,
    showBuffer: vi.fn(showBuffer),
    getRawEditor: vi.fn(() => editor),
  }
  return manager
}

let freshRegistry: ActiveEditorRegistry
beforeEach(async () => {
  vi.resetModules()
  freshRegistry = (await import('@/features/editor/lib/active-editor/active-editor-registry'))
    .activeEditors
})

describe('applyActiveBuffer', () => {
  it('calls showBuffer(paneId, documentUri(doc)) and publishes context to the registry', () => {
    const manager = fakeManager()
    const registry = freshRegistry
    const setSpy = vi.spyOn(registry, 'set')

    const ctx = applyActiveBuffer({ manager, registry }, 'p1', {
      doc: workspaceRef('w1', '/a.ts'),
    })

    expect(manager.showBuffer).toHaveBeenCalledWith('p1', documentUri(workspaceRef('w1', '/a.ts')))
    expect(setSpy).toHaveBeenCalledTimes(1)
    expect(ctx).toMatchObject({
      paneId: 'p1',
      uri: documentUri(workspaceRef('w1', '/a.ts')),
      filePath: '/a.ts',
    })
    expect(ctx?.model).toBe(manager.editor.getModel())
    expect(ctx?.editor).toBe(manager.editor)
    expect(registry.get('p1')?.uri).toBe(documentUri(workspaceRef('w1', '/a.ts')))
  })

  it('is a no-op when the buffer is null', () => {
    const manager = fakeManager()
    const registry = freshRegistry
    const setSpy = vi.spyOn(registry, 'set')

    const ctx = applyActiveBuffer({ manager, registry }, 'p1', null)

    expect(ctx).toBeUndefined()
    expect(manager.showBuffer).not.toHaveBeenCalled()
    expect(setSpy).not.toHaveBeenCalled()
  })

  it('switching to the SAME buffer does not re-notify subscribers', () => {
    const manager = fakeManager()
    const registry = freshRegistry
    applyActiveBuffer({ manager, registry }, 'p1', {
      doc: workspaceRef('w1', '/a.ts'),
    })

    const cb = vi.fn()
    registry.subscribe('p1', cb)
    expect(cb).toHaveBeenCalledTimes(1)

    applyActiveBuffer({ manager, registry }, 'p1', {
      doc: workspaceRef('w1', '/a.ts'),
    })
    expect(cb).toHaveBeenCalledTimes(1)
  })

  it.each([
    [
      'no raw editor/model is available',
      (): PaneSwitchManager => ({ showBuffer: vi.fn(() => true), getRawEditor: vi.fn(() => null) }),
    ],
    ['the document is not open', () => fakeManager(documentUri(workspaceRef('w1', '/a.ts')))],
  ])('returns undefined and publishes nothing when %s', (_label, build) => {
    const registry = freshRegistry
    const setSpy = vi.spyOn(registry, 'set')
    const manager = build()

    const ctx = applyActiveBuffer({ manager, registry }, 'p1', {
      doc: workspaceRef('w1', '/a.ts'),
    })

    expect(manager.showBuffer).toHaveBeenCalledWith('p1', documentUri(workspaceRef('w1', '/a.ts')))
    expect(ctx).toBeUndefined()
    expect(setSpy).not.toHaveBeenCalled()
  })
})
