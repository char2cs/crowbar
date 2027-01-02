import { createElement, type ReactNode } from 'react'
import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { ToldEmpty } from '@/features/agent/chat/told-empty'
import { useBlankPlace } from '@/features/agent/chat/use-blank-place'
import type { Thread } from '@/core/entities/wire/thread'
import { threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import { putEntities, resetEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'

type Facts = Parameters<typeof useBlankPlace>[1]

const UNREAD: Facts = { status: 'connecting', nothingYet: true }
const EMPTY: Facts = { status: 'live', nothingYet: true }
const SPOKEN: Facts = { status: 'live', nothingYet: false }

const listed = (over: Partial<Thread> = {}) =>
  putEntities('thread', [threadRecord({ thread: 'c1', ...over })], 'local')

beforeEach(() => {
  resetEntities()
})

describe('useBlankPlace', () => {
  it.each([
    ['nothing is known', undefined, UNREAD, false],
    ['the list says no turn was ever taken', {}, UNREAD, true],
    ['the list says there was a turn', { lastTurn: { id: 't', status: 'done' } }, UNREAD, false],
    ['the thread is still being made', { state: 'pending' as const }, UNREAD, false],
    ['its feed is read and empty', undefined, EMPTY, true],
    ['it has messages', {}, SPOKEN, false],
  ])('when %s, stands in the middle: %s', (_name, thread, facts, blank) => {
    if (thread) listed(thread)
    expect(renderHook(() => useBlankPlace('c1', facts)).result.current).toBe(blank)
  })

  it('stays at the bottom when the answer says the thread is empty', () => {
    const hook = renderHook((facts: Facts) => useBlankPlace('c1', facts), { initialProps: UNREAD })
    hook.rerender(EMPTY)
    expect(hook.result.current).toBe(false)
  })

  it('stays at the bottom when a list that calls it empty arrives after the box stood', () => {
    const hook = renderHook(() => useBlankPlace('c1', UNREAD))
    act(() => listed())
    expect(hook.result.current).toBe(false)
  })
  it.each([
    ['empty, and the list is not in yet', true, undefined, true],
    ['not empty, whatever the list says', false, {}, false],
    ['nothing, so the list decides', undefined, {}, true],
  ])('when the app says the thread is %s', (_name, told, thread, blank) => {
    if (thread) listed(thread)
    const wrapper = ({ children }: { children: ReactNode }) =>
      createElement(ToldEmpty.Provider, { value: told }, children)
    expect(renderHook(() => useBlankPlace('c1', UNREAD), { wrapper }).result.current).toBe(blank)
  })
})
