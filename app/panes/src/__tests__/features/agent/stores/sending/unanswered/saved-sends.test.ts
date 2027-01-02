import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  claimSend,
  forgetSendsBefore,
  savedSend,
  savedSends,
  saveSend,
} from '@/features/agent/stores/sending/unanswered/saved-sends'

const send = (requestId: string) => ({ requestId, wsId: 'w1', text: requestId })
const idsIn = (chatId: string) => savedSends(chatId).map((held) => held.requestId)

function refuseWrites() {
  vi.spyOn(localStorage, 'setItem').mockImplementation(() => {
    throw new DOMException('full', 'QuotaExceededError')
  })
}

beforeEach(() => localStorage.clear())
afterEach(() => {
  vi.restoreAllMocks()
  forgetSendsBefore(Infinity, () => false)
})

describe('saved sends', () => {
  it('keeps each message of a thread for itself, in the order they were sent', () => {
    saveSend('c:1', send('z'))
    saveSend('c:1', send('a/1'))
    saveSend('c', send('other'))
    expect(idsIn('c:1')).toEqual(['z', 'a/1'])
  })

  it.each([
    { name: 'kept on this device', prepare: () => {}, isUnsaved: undefined },
    { name: 'kept by this page only, and says so', prepare: refuseWrites, isUnsaved: true },
  ])('hands a message to the one who takes it out, once: $name', ({ prepare, isUnsaved }) => {
    prepare()
    expect(saveSend('c1', send('a')).isUnsaved).toBe(isUnsaved)
    expect(idsIn('c1')).toEqual(['a'])
    expect(claimSend('c1', 'a')?.text).toBe('a')
    expect(claimSend('c1', 'a')).toBeNull()
  })

  it('has nothing left once another page took out what it could not update', () => {
    const saved = saveSend('c1', send('a'))
    refuseWrites()
    saveSend('c1', { ...saved, busy: true })
    expect(savedSend('c1', 'a')?.busy).toBe(true)
    localStorage.clear()
    expect(savedSend('c1', 'a')).toBeNull()
  })

  it('forgets the messages of threads that are gone', () => {
    saveSend('c1', send('a'))
    saveSend('c2', send('b'))
    const places = savedSends('c2').map(({ place = 0 }) => place)
    saveSend('c2', send('started since'))
    forgetSendsBefore(places[0]! + 1, (chatId) => chatId === 'c1')
    expect([idsIn('c1'), idsIn('c2')]).toEqual([['a'], ['started since']])
  })
})
