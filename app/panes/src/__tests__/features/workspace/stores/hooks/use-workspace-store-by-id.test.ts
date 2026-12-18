import { act, renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/lib/persistence/layout/workspace-layout', () => ({
  saveWorkspaceLayout: vi.fn().mockResolvedValue(undefined),
}))

import {
  useRegisteredWorkspaceStore,
  useWorkspaceStoreById,
} from '@/features/workspace/stores/hooks/use-workspace-store-by-id'
import {
  destroyWorkspaceStore,
  detachedWorkspaceStore,
  getAllActiveWorkspaceIds,
  getOrCreateWorkspaceStore,
} from '@/features/workspace/stores/registry/workspace-store-registry'

afterEach(() => {
  getAllActiveWorkspaceIds().forEach((id) => destroyWorkspaceStore(id))
})

describe('useRegisteredWorkspaceStore', () => {
  it('falls back to the detached store until the workspace is registered, then follows it', () => {
    const { result } = renderHook(() => useRegisteredWorkspaceStore('ws-a'))
    expect(result.current).toBe(detachedWorkspaceStore())

    let created = detachedWorkspaceStore()
    act(() => {
      created = getOrCreateWorkspaceStore('ws-a')
    })

    expect(result.current).toBe(created)
  })
})

describe('useWorkspaceStoreById', () => {
  it('selects from the registered store and follows its changes', () => {
    const store = getOrCreateWorkspaceStore('ws-a')
    const { result } = renderHook(() => useWorkspaceStoreById('ws-a', (s) => s.files.length))
    expect(result.current).toBe(0)

    act(() =>
      store.getState().fileTreeActions.setFiles([{ name: 'a.ts', path: 'a.ts', isDir: false }]),
    )

    expect(result.current).toBe(1)
  })
})
