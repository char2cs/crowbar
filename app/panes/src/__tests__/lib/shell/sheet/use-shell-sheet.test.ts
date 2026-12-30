import { renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { enterSheetShell, leaveSheetShell } from '@/__tests__/__fixtures__/shell/sheet-shell'
import { useShellSheet } from '@/lib/shell/sheet/use-shell-sheet'
import type { PlacesWish } from '@/sdk/wish/ask/places-wish'

const places = (chosen: string): PlacesWish => ({
  kind: 'places',
  title: 'Where',
  places: [],
  chosen,
})

function show(wish: PlacesWish | null) {
  const shell = enterSheetShell('places')
  const onAnswer = vi.fn()
  const hook = renderHook(({ shown }) => useShellSheet(shown, onAnswer), {
    initialProps: { shown: wish },
  })
  return { shell, onAnswer, ...hook }
}

interface Change {
  name: string
  next: PlacesWish | null
  open: boolean
  chosen: string
}

const CHANGES: Change[] = [
  { name: 'stays up with the same wish', next: places('a'), open: true, chosen: 'a' },
  { name: 'takes what changed', next: places('b'), open: true, chosen: 'b' },
  { name: 'goes when it is not wanted any more', next: null, open: false, chosen: 'a' },
]

afterEach(leaveSheetShell)

describe('useShellSheet', () => {
  it.each(CHANGES)('one sheet $name', ({ next, open, chosen }) => {
    const { shell, rerender } = show(places('a'))

    rerender({ shown: next })

    expect(shell.asked).toHaveLength(1)
    expect(shell.last).toMatchObject({ isOpen: open, wish: { chosen } })
  })

  it('asks for nothing until there is a wish', () => {
    const { shell, rerender } = show(null)
    expect(shell.asked).toHaveLength(0)

    rerender({ shown: places('a') })

    expect(shell.last.isOpen).toBe(true)
  })

  it('closes with the page part that asked for it', () => {
    const { shell, unmount } = show(places('a'))

    unmount()

    expect(shell.last.isOpen).toBe(false)
  })

  it('hands an answer to the part that asked', async () => {
    const { shell, onAnswer } = show(places('a'))

    await shell.answer({ kind: 'pickPlace', place: 'b' })

    expect(onAnswer).toHaveBeenCalledExactlyOnceWith({ kind: 'pickPlace', place: 'b' })
  })
})
