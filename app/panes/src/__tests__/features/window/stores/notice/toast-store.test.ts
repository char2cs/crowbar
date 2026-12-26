import { beforeEach, describe, expect, it, vi } from 'vitest'

const manager = vi.hoisted(() => ({
  add: vi.fn(() => 'toast-id'),
  close: vi.fn(),
}))
vi.mock('@/lib/interaction/toast-manager', () => ({ toastManager: manager }))

import { toast } from '@/features/window/stores/notice/toast-store'

describe('toast', () => {
  beforeEach(() => {
    manager.add.mockClear()
    manager.close.mockClear()
  })

  it.each(['info', 'success', 'warning', 'error'] as const)(
    '%s adds a toast of that type with its message and description',
    (type) => {
      toast[type]('Saved', 'All good')
      expect(manager.add).toHaveBeenCalledWith({
        title: 'Saved',
        description: 'All good',
        type,
      })
    },
  )

  it('show maps the options onto the manager and returns its id', () => {
    const onClick = vi.fn()
    const id = toast.show({
      message: 'Hi',
      description: 'there',
      type: 'info',
      key: 'k1',
      duration: 500,
      action: { label: 'Undo', onClick },
    })
    expect(id).toBe('toast-id')
    expect(manager.add).toHaveBeenCalledWith({
      title: 'Hi',
      description: 'there',
      type: 'info',
      id: 'k1',
      timeout: 500,
      actionProps: { children: 'Undo', onClick },
    })
  })

  it.each([
    ['dismiss', 'a'],
    ['dismissByKey', 'b'],
  ] as const)('%s closes the toast it names', (method, key) => {
    toast[method](key)
    expect(manager.close).toHaveBeenCalledWith(key)
  })
})
