import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/features/agent/api/provider/agent-providers-api', () => ({
  getDefaultPermissionLevel: vi.fn(),
  updateDefaultPermissionLevel: vi.fn(),
}))
vi.mock('@/features/window/stores/notice/toast-store', () => ({ toast: { error: vi.fn() } }))

import {
  getDefaultPermissionLevel,
  updateDefaultPermissionLevel,
<<<<<<< HEAD:app/panes/src/__tests__/features/settings/hooks/provider/use-default-permission-level.test.ts
} from '@/features/agent/api/provider/agent-providers-api'
import { useDefaultPermissionLevel } from '@/features/settings/hooks/provider/use-default-permission-level'
import { toast } from '@/features/window/stores/notice/toast-store'
=======
} from '@/features/agent/api/provider/agent-providers-api'
import { useDefaultPermissionLevel } from '@/features/settings/hooks/provider/use-default-permission-level'
import { toast } from '@/features/window/stores/notice/toast-store'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/settings/hooks/use-default-permission-level.test.ts

beforeEach(() => {
  vi.mocked(getDefaultPermissionLevel).mockReset().mockResolvedValue('trusted')
  vi.mocked(updateDefaultPermissionLevel)
    .mockReset()
    .mockResolvedValue(undefined as never)
  vi.mocked(toast.error).mockReset()
})

describe('useDefaultPermissionLevel', () => {
  it('loads the level for the local daemon', async () => {
    const { result } = renderHook(() => useDefaultPermissionLevel())

    await waitFor(() => expect(result.current.level).toBe('trusted'))
    expect(getDefaultPermissionLevel).toHaveBeenCalledWith()
  })

  it('loads and writes through the given host', async () => {
    const { result } = renderHook(() => useDefaultPermissionLevel('h1'))
    await waitFor(() => expect(result.current.level).toBe('trusted'))

    act(() => result.current.change('full-auto'))

    expect(getDefaultPermissionLevel).toHaveBeenCalledWith('h1')
    expect(updateDefaultPermissionLevel).toHaveBeenCalledWith('full-auto', 'h1')
    expect(result.current.level).toBe('full-auto')
  })

  it.each([[null], ['']])('ignores an empty selection %j', async (empty) => {
    const { result } = renderHook(() => useDefaultPermissionLevel())
    await waitFor(() => expect(result.current.level).toBe('trusted'))

    act(() => result.current.change(empty as never))

    expect(updateDefaultPermissionLevel).not.toHaveBeenCalled()
  })

  it('rolls back and says so when the write fails', async () => {
    vi.mocked(updateDefaultPermissionLevel).mockRejectedValue(new Error('down'))
    const { result } = renderHook(() => useDefaultPermissionLevel())
    await waitFor(() => expect(result.current.level).toBe('trusted'))

    act(() => result.current.change('full-auto'))

    await waitFor(() => expect(result.current.level).toBe('trusted'))
    expect(toast.error).toHaveBeenCalledWith('Could not save permission level', expect.any(String))
  })

  it('says so when the level cannot be loaded', async () => {
    vi.mocked(getDefaultPermissionLevel).mockRejectedValue(new Error('down'))

    renderHook(() => useDefaultPermissionLevel())

    await waitFor(() =>
      expect(toast.error).toHaveBeenCalledWith(
        'Could not load permission level',
        expect.any(String),
      ),
    )
  })
})
