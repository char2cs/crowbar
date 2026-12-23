import { describe, expect, it, vi } from 'vitest'
import type { IModelLike } from '@/features/editor/documents/model/i-model-like'
import { EditorManager } from '@/features/editor/lib/pane/editor-manager'
import type { IEditorLike } from '@/features/editor/lib/monaco-api/i-editor-like'
import type { MonacoEditorApi } from '@/features/editor/lib/monaco-api/monaco-editor-api'

function fakeDocuments(...uris: string[]) {
  const models = new Map(
    uris.map((uri) => [uri, { uri, dispose: vi.fn() } as unknown as IModelLike]),
  )
  return { get: (uri: string) => models.get(uri) ?? null }
}

function fakeEditor(): IEditorLike {
  let model: IModelLike | null = null
  const setModel = (m: IModelLike | null) => {
    model = m
  }
  return {
    setModel: vi.fn(setModel),
    getModel: () => model,
    saveViewState: vi.fn(() => ({ for: model?.uri })),
    restoreViewState: vi.fn(),
    layout: vi.fn(),
    dispose: vi.fn(),
    raw: vi.fn(() => ({ id: 'raw-editor' })),
  }
}

function fakeEditorApi(): MonacoEditorApi & { created: IEditorLike[] } {
  const created: IEditorLike[] = []
  const create = () => {
    const ed = fakeEditor()
    created.push(ed)
    return ed
  }
  return { created, create: vi.fn(create) }
}

const A = 'crowbar://editor/a'
const B = 'crowbar://editor/b'

function setup(...panes: string[]) {
  const ea = fakeEditorApi()
  const documents = fakeDocuments(A, B)
  const m = new EditorManager(ea, documents)
  for (const pane of panes) m.mountPane(pane, {} as HTMLElement)
  return { ea, documents, m }
}

describe('EditorManager', () => {
  it('creates exactly one widget per pane', () => {
    const { ea, m } = setup('p1')
    m.mountPane('p1', {} as HTMLElement)
    expect(ea.create).toHaveBeenCalledTimes(1)
  })

  it('showBuffer swaps to the open document’s model without a new widget', () => {
    const { ea, documents, m } = setup('p1')
    expect(m.showBuffer('p1', A)).toBe(true)
    expect(m.showBuffer('p1', B)).toBe(true)
    expect(ea.create).toHaveBeenCalledTimes(1)
    expect(ea.created[0].getModel()).toBe(documents.get(B))
  })

  it.each([
    ['an open document', B, true],
    ['a document that is not open', 'crowbar://editor/closed', false],
  ])(
    'showBuffer of %s answers %s and shows its model or leaves the pane empty',
    (_l, uri, shown) => {
      const { ea, documents, m } = setup('p1')
      m.showBuffer('p1', A)

      expect(m.showBuffer('p1', uri)).toBe(shown)
      expect(ea.created[0].getModel()).toBe(documents.get(uri))
    },
  )

  it('round-trips view-state: state saved on leaving a document is restored on returning', () => {
    const { ea, m } = setup('p1')
    m.showBuffer('p1', A)
    const ed = ea.created[0]
    const stateA = { scroll: 42 }
    ed.saveViewState = () => stateA
    m.showBuffer('p1', B)
    m.showBuffer('p1', A)
    expect(ed.restoreViewState).toHaveBeenCalledWith(stateA)
  })

  it('two panes on one document show its one model', () => {
    const { ea, m } = setup('p1', 'p2')
    m.showBuffer('p1', A)
    m.showBuffer('p2', A)
    expect(ea.created[0].getModel()).toBe(ea.created[1].getModel())
  })

  it('closeBuffer forgets where the pane was in that document', () => {
    const { ea, m } = setup('p1')
    m.showBuffer('p1', A)
    m.showBuffer('p1', B)
    m.closeBuffer('p1', A)
    m.showBuffer('p1', A)
    expect(ea.created[0].restoreViewState).not.toHaveBeenCalled()
  })

  it('unmountPane disposes the widget and leaves the document’s model alone', () => {
    const { ea, documents, m } = setup('p1')
    m.showBuffer('p1', A)
    m.unmountPane('p1')
    expect(ea.created[0].dispose).toHaveBeenCalled()
    expect(documents.get(A)!.dispose).not.toHaveBeenCalled()
  })

  it('a remounted pane restores where its disposed widget was in the document', () => {
    const { ea, m } = setup('p1')
    m.showBuffer('p1', A)
    m.unmountPane('p1')
    m.mountPane('p1', {} as HTMLElement)
    m.showBuffer('p1', A)
    expect(ea.created[1].restoreViewState).toHaveBeenCalledWith({ for: A })
  })

  it('getRawEditor exposes the underlying editor for a mounted pane', () => {
    const { m } = setup()
    expect(m.getRawEditor('p1')).toBeNull()
    m.mountPane('p1', {} as HTMLElement)
    expect(m.getRawEditor('p1')).toEqual({ id: 'raw-editor' })
  })
})
