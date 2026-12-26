import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { ChangedFileLine } from '@/changes/tree/row/changed-file-line'
import type { ChangedFileRow } from '@/changes/tree/node/changed-file-row'
import type { ChangedStatus } from '@/changes/tree/status/changed-status'

function row(status: ChangedStatus, overrides: Partial<ChangedFileRow> = {}): ChangedFileRow {
  return {
    kind: 'file',
    file: { path: 'src/a.ts', status, added: 3, deleted: 1, signature: 's' },
    name: 'a.ts',
    depth: 1,
    threads: 0,
    viewed: false,
    ...overrides,
  }
}

function toneOf(element: HTMLElement): string | undefined {
  return element.dataset.tone
}

describe('ChangedFileLine', () => {
  it.each([
    ['added', 'A', 'positive'],
    ['untracked', 'U', 'positive'],
    ['modified', 'M', 'warning'],
    ['conflicted', 'M', 'negative'],
    ['deleted', 'D', 'negative'],
    ['renamed', 'R', 'accent'],
  ] as const)('a %s file shows %s in its tone token', (status, letter, tone) => {
    render(<ChangedFileLine row={row(status)} compact={false} onOpen={vi.fn()} />)
    expect(toneOf(screen.getByText(letter))).toBe(tone)
    expect(toneOf(screen.getByText('a.ts'))).toBe(tone)
  })

  it('a viewed file mutes its name and keeps the tone of its letter', () => {
    render(
      <ChangedFileLine row={row('added', { viewed: true })} compact={false} onOpen={vi.fn()} />,
    )
    expect(toneOf(screen.getByText('a.ts'))).toBe('muted')
    expect(toneOf(screen.getByText('A'))).toBe('positive')
  })

  it('opens the review at its path when clicked, and shows counts and open threads', () => {
    const onOpen = vi.fn()
    render(<ChangedFileLine row={row('modified', { threads: 2 })} compact onOpen={onOpen} />)

    expect(screen.getByText('+3')).toBeTruthy()
    expect(screen.getByText('-1')).toBeTruthy()
    expect(screen.getByText('2')).toBeTruthy()
    fireEvent.click(screen.getByTitle('src/a.ts'))
    expect(onOpen).toHaveBeenCalledWith('src/a.ts')
  })
})
