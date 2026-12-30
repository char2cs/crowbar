import { describe, expect, it, vi } from 'vitest'
import type { PaneChannel } from '@/sdk/pane/pane-channel'
import { PaneClient } from '@/sdk/pane/pane-client'
import { REQUEST_TIMEOUT_MS } from '@/sdk/sdk-limits'
import type { Wish } from '@/sdk/wish/wish'

describe('OpenWishes', () => {
  const button = (id: string, title: string) => ({
    id,
    title,
    role: 'main' as const,
    enabled: true,
  })
  const places: Wish = { kind: 'places', title: 'Where it runs', places: [] }
  const menu: Wish = {
    kind: 'menu',
    anchor: { x: 1, y: 2, width: 44, height: 44 },
    groups: [{ entries: [button('copy', 'Copy')] }],
  }
  const confirm: Wish = {
    kind: 'confirm',
    title: 'Delete the thread?',
    accept: button('accept', 'Delete'),
    cancel: button('cancel', 'Cancel'),
  }

  function asked(wish: Wish) {
    const heard = vi.fn()
    const posted: Record<string, unknown>[] = []
    const channel: PaneChannel = {
      post: (text) => posted.push(JSON.parse(text) as Record<string, unknown>),
      onmessage: null,
    }
    const open = new PaneClient(channel, 'core.chat').wish(wish, heard)
    const { id } = posted[0] as { id: number }
    const answer = (answer: object, to = id) =>
      channel.onmessage?.(JSON.stringify({ sdk: 1, kind: 'sheet.answer', id: to, answer }))
    return { heard, open, id, answer, posted }
  }

  it('shows, changes and closes one sheet under one id', () => {
    const { open, id, posted } = asked(places)
    const changed = { ...places, chosen: 'here' }
    open.change(changed)
    open.close()
    open.change(places)
    open.close()
    expect(posted).toEqual([
      { sdk: 1, kind: 'sheet.show', id, wish: places },
      { sdk: 1, kind: 'sheet.change', id, wish: changed },
      { sdk: 1, kind: 'sheet.close', id },
    ])
  })

  it('hears every answer of a sheet until it is closed, and none of another', () => {
    const { heard, id, answer } = asked(places)
    answer({ kind: 'pickPlace', place: 'here' })
    answer({ kind: 'pickPlace', place: 'other' }, id + 1)
    answer({ kind: 'pickPlace', place: 'there' })
    answer({ kind: 'closed' })
    answer({ kind: 'pickPlace', place: 'late' })
    expect(heard.mock.calls).toEqual([
      [{ kind: 'pickPlace', place: 'here' }],
      [{ kind: 'pickPlace', place: 'there' }],
      [{ kind: 'closed' }],
    ])
  })

  it.each([
    ['a menu', menu, { kind: 'pickEntry', entry: 'copy' }],
    ['a confirmation', confirm, { kind: 'confirmed' }],
  ])('is done with %s after one answer', (_name, wish, first) => {
    const { heard, open, answer, posted } = asked(wish)
    answer(first)
    answer({ kind: 'closed' })
    open.close()
    expect(heard.mock.calls).toEqual([[first]])
    expect(posted).toHaveLength(1)
  })

  it('waits for a person as long as they take', () => {
    vi.useFakeTimers()
    const { heard, answer } = asked(confirm)
    vi.advanceTimersByTime(REQUEST_TIMEOUT_MS * 10)
    vi.useRealTimers()
    answer({ kind: 'confirmed' })
    expect(heard).toHaveBeenCalledWith({ kind: 'confirmed' })
  })
})
