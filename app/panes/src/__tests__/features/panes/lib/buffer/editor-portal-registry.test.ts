import { afterEach, describe, expect, it, vi } from 'vitest'
import {
  clearEditorPortalEntry,
  getEditorPortalEntry,
  setEditorPortalEntry,
  subscribeEditorPortalEntry,
} from '@/features/panes/lib/buffer/editor-portal-registry'
import type { EditorPortalEntry } from '@/features/panes/types/editor/editor-portal-entry'

const claimed: HTMLDivElement[] = []

afterEach(() => {
  claimed.splice(0).forEach((node) => {
    clearEditorPortalEntry('p1', node)
    clearEditorPortalEntry('p2', node)
  })
})

function entry(overrides: Partial<EditorPortalEntry> = {}): EditorPortalEntry {
  const node = overrides.node ?? document.createElement('div')
  claimed.push(node)
  return {
    activeEditorBufferId: 'buf-a',
    isActiveSurface: true,
    showing: true,
    ...overrides,
    node,
  }
}

describe('editor-portal-registry', () => {
  it('set then get returns the latest entry for a pane', () => {
    const e = entry()
    setEditorPortalEntry('p1', e)
    expect(getEditorPortalEntry('p1')).toBe(e)
  })

  it('subscribe fires immediately with the current entry, then on every change', () => {
    const e1 = entry()
    setEditorPortalEntry('p1', e1)
    const cb = vi.fn()
    subscribeEditorPortalEntry('p1', cb)
    expect(cb).toHaveBeenCalledTimes(1)
    expect(cb).toHaveBeenLastCalledWith(e1)

    const e2 = entry({ activeEditorBufferId: 'buf-b' })
    setEditorPortalEntry('p1', e2)
    expect(cb).toHaveBeenCalledTimes(2)
    expect(cb).toHaveBeenLastCalledWith(e2)
  })

  it('subscribe fires immediately with undefined when nothing is published yet', () => {
    const cb = vi.fn()
    subscribeEditorPortalEntry('p1', cb)
    expect(cb).toHaveBeenCalledTimes(1)
    expect(cb).toHaveBeenLastCalledWith(undefined)
  })

  it.each([
    ['isolates panes: publishing p2 does not notify p1 subscribers', 'p2', 'subscribed'],
    ['unsubscribe stops further calls', 'p1', 'unsubscribed'],
  ])('%s', (_, publishedPane, subscription) => {
    const cb = vi.fn()
    const off = subscribeEditorPortalEntry('p1', cb)
    if (subscription === 'unsubscribed') off()
    setEditorPortalEntry(publishedPane, entry())
    expect(cb).toHaveBeenCalledTimes(1)
  })

  it('leaves the editor with the host on screen while a hidden one claims it too', () => {
    const onScreen = entry()
    setEditorPortalEntry('p1', onScreen)
    setEditorPortalEntry('p1', entry({ showing: false }))
    expect(getEditorPortalEntry('p1')).toBe(onScreen)
  })

  it('gives the editor back to the other host once the newer one leaves', () => {
    const below = entry()
    const above = entry()
    setEditorPortalEntry('p1', below)
    setEditorPortalEntry('p1', above)
    expect(getEditorPortalEntry('p1')).toBe(above)
    clearEditorPortalEntry('p1', above.node)
    expect(getEditorPortalEntry('p1')).toBe(below)
  })

  it('clearEditorPortalEntry notifies subscribers with undefined and drops the entry', () => {
    const only = entry()
    setEditorPortalEntry('p1', only)
    const cb = vi.fn()
    subscribeEditorPortalEntry('p1', cb)
    clearEditorPortalEntry('p1', only.node)
    expect(cb).toHaveBeenLastCalledWith(undefined)
    expect(getEditorPortalEntry('p1')).toBeUndefined()
  })

  it('clearing a pane with no entry and no subscribers is a harmless no-op', () => {
    expect(() => clearEditorPortalEntry('p1', document.createElement('div'))).not.toThrow()
  })
})
