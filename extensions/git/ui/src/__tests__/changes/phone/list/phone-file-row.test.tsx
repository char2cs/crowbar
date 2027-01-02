import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { PhoneFileRow } from '@/changes/phone/list/phone-file-row'

const FILE = listed('src/a.ts', { additions: 6, deletions: 2, status: 'added' })

function row(over: Partial<Parameters<typeof PhoneFileRow>[0]> = {}) {
  const props = { file: FILE, threads: 0, viewed: false, tick: 'none' as const }
  const calls = { onOpen: vi.fn(), onTick: vi.fn() }
  const { container } = render(<PhoneFileRow {...props} {...calls} {...over} />)
  return { container, ...calls }
}

describe('PhoneFileRow', () => {
  it('shows the name, the folder, what happened, the lines and the comments', () => {
    const { container } = row({ threads: 3 })
    const button = screen.getByRole('button', {
      name: 'a.ts, in src, new, 6 lines added, 2 removed, 3 comments',
    })
    expect(button.textContent).toBe('a.tssrcA+6−23')
    expect(container.querySelector('[data-viewed="false"]')).toBeTruthy()
  })

  it('opens the file on a tap', () => {
    const { onOpen } = row()
    fireEvent.click(screen.getByRole('button'))
    expect(onOpen).toHaveBeenCalledWith('src/a.ts')
  })

  it.each([
    ['none', 0],
    ['space', 0],
    ['on', 1],
    ['off', 1],
  ] as const)('with the tick %s shows %i boxes', (tick, boxes) => {
    row({ tick })
    expect(screen.queryAllByRole('checkbox')).toHaveLength(boxes)
  })

  it.each([
    ['on', true],
    ['off', false],
  ] as const)('ticks with the box %s', (tick, checked) => {
    const { onTick, onOpen } = row({ tick })
    const box = screen.getByRole<HTMLInputElement>('checkbox', { name: 'Commit src/a.ts' })
    expect(box.checked).toBe(checked)
    fireEvent.click(box)
    expect(onTick).toHaveBeenCalledWith('src/a.ts')
    expect(onOpen).not.toHaveBeenCalled()
  })
})
