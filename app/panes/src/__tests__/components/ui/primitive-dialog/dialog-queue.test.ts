import { describe, expect, it, vi } from 'vitest'
import { dialogQueue } from '@/components/ui/primitive-dialog/dialog-queue'
import type { DialogRequest } from '@/components/ui/primitive-dialog/dialog-request'

function request(id: number): DialogRequest {
  return {
    id,
    kind: 'confirm',
    title: 'T',
    message: 'M',
    confirmLabel: 'Confirm',
    cancelLabel: 'Cancel',
    destructive: false,
    onConfirm: vi.fn(),
    onDismiss: vi.fn(),
  }
}

describe('dialogQueue', () => {
  it.each([1, 5])('hands out increasing request ids (step %i)', (step) => {
    const first = dialogQueue.requestId()
    const ids = Array.from({ length: step }, () => dialogQueue.requestId())

    expect(ids.at(-1)).toBe(first + step)
  })

  it('backlogs requests until a host attaches, then delivers directly', () => {
    const queued = request(1)
    const live = request(2)
    const deliver = vi.fn()

    dialogQueue.enqueue(queued)
    const detach = dialogQueue.attach(deliver)
    dialogQueue.enqueue(live)

    expect(dialogQueue.drain()).toEqual([queued])
    expect(dialogQueue.drain()).toEqual([])
    expect(deliver).toHaveBeenCalledWith(live)
    detach()
  })

  it('backlogs again once the host detaches', () => {
    const deliver = vi.fn()
    const detach = dialogQueue.attach(deliver)
    detach()

    dialogQueue.enqueue(request(3))

    expect(deliver).not.toHaveBeenCalled()
    expect(dialogQueue.drain()).toHaveLength(1)
  })
})
