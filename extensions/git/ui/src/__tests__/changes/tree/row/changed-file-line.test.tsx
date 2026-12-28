import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { ChangedFileLine } from '@/changes/tree/row/changed-file-line'
import type { ListedFile } from '@/listing/listed-file'

function show(over: Partial<ListedFile>, viewed = false) {
  const onOpen = vi.fn()
  const entry = { label: 'a.ts', file: listed('src/a.ts', over) }
  render(
    <ChangedFileLine
      row={{ kind: 'file', path: 'src/a.ts', depth: 1, entry }}
      viewed={viewed}
      threads={2}
      compact
      onOpen={onOpen}
    />,
  )
  return onOpen
}

function toneOf(element: HTMLElement): string | undefined {
  return element.dataset.tone
}

describe('ChangedFileLine', () => {
  it.each([
    ['added', 'A', 'positive'],
    ['untracked', 'A', 'positive'],
    ['modified', 'M', 'warning'],
    ['deleted', 'D', 'negative'],
    ['renamed', 'R', 'accent'],
  ] as const)('a %s file shows %s in its tone token', (status, letter, tone) => {
    show({ status })
    expect(toneOf(screen.getByText(letter))).toBe(tone)
    expect(toneOf(screen.getByText('a.ts'))).toBe(tone)
  })

  it('a viewed file mutes its name and keeps the tone of its letter', () => {
    show({ status: 'added' }, true)
    expect(toneOf(screen.getByText('a.ts'))).toBe('muted')
    expect(toneOf(screen.getByText('A'))).toBe('positive')
  })

  it('opens the review at its path when clicked, and shows counts and open threads', () => {
    const onOpen = show({ additions: 3, deletions: 1 })

    expect(screen.getByText('+3')).toBeTruthy()
    expect(screen.getByText('-1')).toBeTruthy()
    expect(screen.getByText('2')).toBeTruthy()
    fireEvent.click(screen.getByTitle('src/a.ts'))
    expect(onOpen).toHaveBeenCalledWith('src/a.ts')
  })
})
