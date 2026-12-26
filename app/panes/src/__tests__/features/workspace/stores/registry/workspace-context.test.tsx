import { renderHook } from '@testing-library/react'
import { createElement, type ReactNode } from 'react'
import { describe, expect, it, vi } from 'vitest'

vi.mock('@/lib/persistence/layout/workspace-layout', () => ({
  saveWorkspaceLayout: vi.fn().mockResolvedValue(undefined),
}))

import { createWorkspaceStore } from '@/features/workspace/stores/workspace-store'
import {
  useWorkspaceStore,
  WorkspaceStoreContext,
} from '@/features/workspace/stores/registry/workspace-context'

describe('useWorkspaceStore', () => {
  it('hands out the store the provider supplies', () => {
    const store = createWorkspaceStore('ws-a')
    const wrapper = ({ children }: { children: ReactNode }) =>
      createElement(WorkspaceStoreContext.Provider, { value: store }, children)

    const { result } = renderHook(() => useWorkspaceStore(), { wrapper })

    expect(result.current).toBe(store)
  })

  it('refuses to be used outside a provider', () => {
    vi.spyOn(console, 'error').mockImplementation(() => {})
    expect(() => renderHook(() => useWorkspaceStore())).toThrow(/inside WorkspaceStoreContext/)
  })
})
