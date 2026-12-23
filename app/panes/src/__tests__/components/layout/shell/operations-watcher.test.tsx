import { act, render } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { OperationsWatcher } from '@/components/layout/shell/operations-watcher'
import { toast } from '@/features/window/stores/notice/toast-store'
import { streamOperation, resetOperations } from '@/__tests__/__fixtures__/daemon/operations'
import type { Operation } from '@/core/entities/operation/operation'
import { useConnectionStore } from '@/lib/ws/connection/connection-store'

vi.mock('@/features/window/stores/notice/toast-store', () => ({ toast: { show: vi.fn() } }))

function op(over: Partial<Operation>): Operation {
  return {
    id: 'op1',
    kind: 'git.push',
    spaceId: 's1',
    label: 'Push main',
    state: 'running',
    items: [],
    dismissed: false,
    version: 1,
    createdAt: '2026-10-28T12:00:00Z',
    updatedAt: '2026-10-28T12:00:00Z',
    ...over,
  }
}

const removeFailure = {
  id: 'op2',
  label: 'Remove feature/a',
  state: 'failed' as const,
  error: { code: 'internal' as const, message: 'rm: busy' },
}

const removeBusy = { key: 'op2', message: 'Remove feature/a failed', description: 'rm: busy' }

const branch = (id: string, label: string) => ({ id, label })

const partialImportFailure = {
  state: 'failed' as const,
  version: 2,
  error: { code: 'partial' as const, message: '2 of 3 failed' },
  items: [
    { ...branch('c1', 'feature/a'), state: 'succeeded' as const },
    {
      ...branch('c2', 'feature/b'),
      state: 'failed' as const,
      error: { code: 'not_found' as const, message: "branch 'feature/b' is not on origin" },
    },
    {
      ...branch('c3', 'feature/c'),
      state: 'failed' as const,
      error: { code: 'conflict' as const, message: 'a worktree already uses feature/c' },
    },
  ],
}

beforeEach(() => {
  vi.clearAllMocks()
  resetOperations()
})

describe('OperationsWatcher', () => {
  it('toasts the label and reason when an operation it saw running fails', () => {
    render(<OperationsWatcher />)
    act(() => streamOperation(op({})))
    act(() =>
      streamOperation(
        op({ state: 'failed', version: 2, error: { code: 'internal', message: 'origin gone' } }),
      ),
    )

    expect(toast.show).toHaveBeenCalledTimes(1)
    expect(toast.show).toHaveBeenCalledWith({
      key: 'op1',
      type: 'error',
      message: 'Push main failed',
      description: 'origin gone',
    })
  })

  it.each([
    { name: 'does not toast a snapshot operation first seen failed', snapshot: true, shown: [] },
    {
      name: 'toasts an operation first seen failed on a live frame',
      snapshot: false,
      shown: [expect.objectContaining(removeBusy)],
    },
  ])('$name', ({ snapshot, shown }) => {
    streamOperation(op({ state: 'failed', error: { code: 'internal', message: 'old' } }))
    render(<OperationsWatcher />)
    act(() => streamOperation(op({ ...removeFailure, snapshot })))

    expect(vi.mocked(toast.show).mock.calls.map(([shownToast]) => shownToast)).toEqual(shown)
  })

  it.each(['lapsed', 'cancelled'] as const)('does not toast an operation that %s', (state) => {
    render(<OperationsWatcher />)
    act(() => streamOperation(op({})))
    act(() => streamOperation(op({ state, version: 2 })))

    expect(toast.show).not.toHaveBeenCalled()
  })

  it('an operation refused while the daemon migrates shows the migrating state, not a toast', () => {
    useConnectionStore.setState(useConnectionStore.getInitialState())
    render(<OperationsWatcher />)
    act(() => streamOperation(op({})))
    const migrating = { code: 'daemon_migrating' as const, message: 'upgrading (step 2 of 7)' }
    act(() => streamOperation(op({ state: 'failed', version: 2, error: migrating })))

    expect(toast.show).not.toHaveBeenCalled()
    expect(useConnectionStore.getState().migrating).toEqual({ message: migrating.message })
  })

  it('a partly failed import names each failed branch and its reason', () => {
    const running = op({ kind: 'branch.import', label: 'Import 3 branches' })
    render(<OperationsWatcher />)
    act(() => streamOperation(running))
    act(() => streamOperation({ ...running, ...partialImportFailure }))

    expect(toast.show).toHaveBeenCalledWith(
      expect.objectContaining({
        message: 'Import 3 branches failed',
        description:
          "2 of 3 failed: feature/b — branch 'feature/b' is not on origin; feature/c — a worktree already uses feature/c",
      }),
    )
  })
})
