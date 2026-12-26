import { act, renderHook } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { useThreadItemState } from '@/review/thread/item/use-thread-item-state'

function setup(onEditMessage = vi.fn().mockResolvedValue(undefined)) {
  const handlers = {
    threadId: 't1',
    onEditMessage,
    onDeleteMessage: vi.fn().mockResolvedValue(undefined),
    onDeleteThread: vi.fn().mockResolvedValue(undefined),
  }
  return { handlers, hook: renderHook(() => useThreadItemState(handlers)) }
}

describe('useThreadItemState', () => {
  it('leaves edit mode after a saved edit and stays in it after a failed one', async () => {
    const failing = setup(vi.fn().mockRejectedValue(new Error('no')))
    const saving = setup()
    act(() => failing.hook.result.current.setEditingId('m1'))
    act(() => saving.hook.result.current.setEditingId('m1'))

    await act(() => failing.hook.result.current.submitEdit('m1', 'body'))
    await act(() => saving.hook.result.current.submitEdit('m1', 'body'))

    expect(failing.hook.result.current.editingId).toBe('m1')
    expect(saving.hook.result.current.editingId).toBeNull()
    expect(saving.handlers.onEditMessage).toHaveBeenCalledWith('t1', 'm1', 'body')
  })

  it.each([
    { target: { messageId: 'm1', isRoot: true }, thread: 1, message: 0 },
    { target: { messageId: 'm2', isRoot: false }, thread: 0, message: 1 },
  ])(
    'deleting $target removes the thread or only the message',
    async ({ target, thread, message }) => {
      const { handlers, hook } = setup()
      act(() => hook.result.current.setPendingDelete(target))

      await act(() => hook.result.current.confirmDelete())

      expect(handlers.onDeleteThread).toHaveBeenCalledTimes(thread)
      expect(handlers.onDeleteMessage).toHaveBeenCalledTimes(message)
      expect(hook.result.current.pendingDelete).toBeNull()
    },
  )

  it('ignores a confirmation when nothing is pending', async () => {
    const { handlers, hook } = setup()

    await act(() => hook.result.current.confirmDelete())

    expect(handlers.onDeleteThread).not.toHaveBeenCalled()
    expect(handlers.onDeleteMessage).not.toHaveBeenCalled()
  })
})
