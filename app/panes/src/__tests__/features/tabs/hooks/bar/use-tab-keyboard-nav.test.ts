import { renderHook } from '@testing-library/react'
import type { KeyboardEvent } from 'react'
import { describe, expect, it, vi } from 'vitest'
import type { PaneContent } from '@/features/panes/types/content/pane-content'
import { useTabKeyboardNav } from '@/features/tabs/hooks/bar/use-tab-keyboard-nav'

function buffer(id: string, extra: Partial<PaneContent> = {}) {
  return {
    id,
    type: 'editor',
    authority: 'workspace',
    path: `${id}.ts`,
    name: `${id}.ts`,
    workspaceId: 'w1',
    isDirty: false,
    isVirtual: false,
    ...extra,
  } as PaneContent
}

function setup(buffers: PaneContent[]) {
  const focus = [vi.fn(), vi.fn(), vi.fn()]
  const handlers = {
    onTabClick: vi.fn(),
    onUpdateActivePath: vi.fn(),
    onAnnounce: vi.fn(),
    onCloseTab: vi.fn(),
  }
  const { result } = renderHook(() =>
    useTabKeyboardNav({
      sortedBuffers: buffers,
      tabRefs: { current: focus.map((f) => ({ focus: f }) as unknown as HTMLDivElement) },
      ...handlers,
    }),
  )
  const press = (key: string, index: number) => {
    const preventDefault = vi.fn()
    result.current({ key, preventDefault } as unknown as KeyboardEvent, index)
    return preventDefault
  }
  return { press, focus, ...handlers }
}

const three = () => [
  buffer('a'),
  buffer('b', { isDirty: true } as Partial<PaneContent>),
  buffer('c'),
]

describe('useTabKeyboardNav', () => {
  it.each([
    ['ArrowLeft', 1, 0],
    ['ArrowRight', 1, 2],
    ['Home', 2, 0],
    ['End', 0, 2],
  ])('%s from tab %i activates and focuses tab %i', (key, from, to) => {
    const nav = setup(three())

    const preventDefault = nav.press(key, from)

    expect(preventDefault).toHaveBeenCalled()
    expect(nav.onTabClick).toHaveBeenCalledWith(['a', 'b', 'c'][to])
    expect(nav.onUpdateActivePath).toHaveBeenCalledWith(`${['a', 'b', 'c'][to]}.ts`)
    expect(nav.focus[to]).toHaveBeenCalled()
  })

  it.each([
    ['ArrowLeft', 0],
    ['ArrowRight', 2],
  ])('%s at the edge does nothing', (key, from) => {
    const nav = setup(three())

    nav.press(key, from)

    expect(nav.onTabClick).not.toHaveBeenCalled()
  })

  it('announces unsaved changes when switching to a dirty tab', () => {
    const nav = setup(three())

    nav.press('ArrowRight', 0)

    expect(nav.onAnnounce).toHaveBeenCalledWith('Switched to b.ts, unsaved changes')
  })

  it.each(['Delete', 'Backspace'])('%s closes an unpinned tab', (key) => {
    const nav = setup(three())

    nav.press(key, 0)

    expect(nav.onCloseTab).toHaveBeenCalledWith('a')
    expect(nav.onAnnounce).toHaveBeenCalledWith('Closed a.ts')
  })

  it('refuses to close a pinned tab', () => {
    const nav = setup([buffer('a', { isPinned: true })])

    const preventDefault = nav.press('Delete', 0)

    expect(nav.onCloseTab).not.toHaveBeenCalled()
    expect(preventDefault).not.toHaveBeenCalled()
    expect(nav.onAnnounce).toHaveBeenCalledWith('Cannot close pinned tab a.ts')
  })

  it.each(['Enter', ' '])('%j activates the tab', (key) => {
    const nav = setup(three())

    nav.press(key, 1)

    expect(nav.onTabClick).toHaveBeenCalledWith('b')
    expect(nav.onAnnounce).toHaveBeenCalledWith('Activated b.ts, unsaved changes')
  })

  it('ignores other keys and out of range indices', () => {
    const nav = setup(three())

    nav.press('x', 0)
    nav.press('Enter', 9)

    expect(nav.onTabClick).not.toHaveBeenCalled()
  })
})
