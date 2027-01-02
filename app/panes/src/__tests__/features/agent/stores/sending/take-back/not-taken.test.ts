import { beforeEach, describe, expect, it, vi } from 'vitest'
import { resetChatStore } from '@/__tests__/__fixtures__/chat/agent-chat'
import { notTaken } from '@/features/agent/stores/sending/take-back/not-taken'
import { savedSend, saveSend } from '@/features/agent/stores/sending/unanswered/saved-sends'
import { ApiError } from '@/lib/errors/problem/api-error'
import * as errors from '@/lib/errors/report'
import { toastManager } from '@/lib/interaction/toast-manager'

const send = { requestId: 'r1', wsId: 'w1', text: 'mine' }

beforeEach(() => {
  resetChatStore()
  localStorage.clear()
  vi.spyOn(errors, 'report').mockImplementation(() => {})
})

describe('notTaken', () => {
  const gone = new ApiError('unknown', 404, 'not_found')
  const older = new ApiError('no route', 404)
  const taken = new ApiError('taken', 409, 'conflict')
  const denied = new ApiError('who', 401)

  it.each([
    { name: 'gone, and ours', error: gone, isOwn: true, isKept: true, back: 'mine', isOpen: false },
    { name: 'gone, not ours', error: gone, isOwn: false, isKept: true, back: null, isOpen: false },
    { name: 'taken already', error: taken, isOwn: true, isKept: true, back: null, isOpen: false },
    { name: 'refused', error: denied, isOwn: true, isKept: true, back: null, isOpen: true },
    { name: 'too old to edit', error: older, isOwn: true, isKept: true, back: null, isOpen: true },
    { name: 'dismissed', error: older, isOwn: true, isKept: false, back: null, isOpen: false },
  ])('$name', ({ error, isOwn, isKept, back, isOpen }) => {
    saveSend('c1', { ...send, takeBack: { id: 't1', isKept }, busy: true })
    const before = isOwn ? send : null

    expect(notTaken('c1', { requestId: 'r1', before, isOwn }, error)).toBe(back)

    expect(savedSend('c1', 'r1') !== null).toBe(isOpen)
    expect(savedSend('c1', 'r1')?.takeBack).toBeUndefined()
  })

  it('says so when the message waits on a computer that is too old', () => {
    const toasts = vi.spyOn(toastManager, 'add').mockReturnValue('')
    saveSend('c1', { ...send, takeBack: { id: 't1', isKept: false } })
    notTaken('c1', { requestId: 'r1', before: null, isOwn: false }, older)
    expect(toasts).toHaveBeenCalledOnce()
  })
})
