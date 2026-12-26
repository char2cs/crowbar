import { describe, it, expect, beforeEach, vi } from 'vitest'
import { loadFromLocalStorage } from '@/features/workspace/stores/workspace-persistence'

describe('workspace-persistence', () => {
  beforeEach(() => {
    localStorage.clear()
    vi.restoreAllMocks()
  })

  it('loadFromLocalStorage returns the saved snapshot', () => {
    localStorage.setItem('workspace:ws-2:state', JSON.stringify({ recentFiles: [] }))
    const snap = loadFromLocalStorage('ws-2')
    expect(snap?.recentFiles).toEqual([])
  })

  it.each([
    ['unknown wsId', 'ws-unknown', null],
    ['corrupt data', 'ws-corrupt', '{{not json}}'],
  ])('loadFromLocalStorage returns null for %s', (_name, wsId, stored) => {
    if (stored) localStorage.setItem(`workspace:${wsId}:state`, stored)
    expect(loadFromLocalStorage(wsId)).toBeNull()
  })
})
