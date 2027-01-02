import { open } from '@crowbar/pane-sdk'
import { fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { cardState } from '@/__tests__/__fixtures__/phone/merge-card-state'
import { listed } from '@/__tests__/__fixtures__/listed'
import { PhoneFileList } from '@/changes/phone/list/phone-file-list'
import { revealParams } from '@/review/session/reveal-params'
import { markOf } from '@/viewed/file-signature'

vi.mock('@crowbar/pane-sdk', () => ({ open: vi.fn() }))

const FILES = [listed('a.ts'), listed('src/z.ts')]

const SEEN = new Map([[markOf(FILES[0]).path, markOf(FILES[0]).signature]])

const NOW = 1_700_000_000_000

beforeEach(() => {
  vi.setSystemTime(NOW)
  vi.mocked(open).mockReset()
})

function list(ticks: ReturnType<typeof cardState> | null) {
  return render(
    <PhoneFileList files={FILES} threads={{ 'src/z.ts': 1 }} marks={SEEN} ticks={ticks} />,
  )
}

afterEach(() => void vi.useRealTimers())

describe('PhoneFileList', () => {
  it('lists the files flat, with their comments and which were viewed', () => {
    list(null)
    expect(screen.getAllByRole('button').map((row) => row.getAttribute('aria-label'))).toEqual([
      'a.ts, 1 line added, viewed',
      'z.ts, in src, 1 line added, 1 comment',
    ])
    expect(screen.queryByRole('checkbox')).toBeNull()
  })

  it('stands a tick only on the files that are not committed', () => {
    const ticks = cardState({
      skipped: new Set(['a.ts']),
      uncommitted: { ...cardState().uncommitted, files: [listed('a.ts'), listed('gone.ts')] },
    })
    list(ticks)
    const boxes = screen.getAllByRole<HTMLInputElement>('checkbox')
    expect(boxes.map((box) => [box.getAttribute('aria-label'), box.checked])).toEqual([
      ['Commit a.ts', false],
      ['Commit gone.ts', true],
    ])
  })

  it.each([
    ['a changed file', 'z.ts', 'src/z.ts', null],
    ['a file only the commit knows', 'gone.ts', null, 'gone.ts'],
  ])('on a tap of %s opens or ticks it', (_name, name, opened, ticked) => {
    const ticks = cardState({
      uncommitted: { ...cardState().uncommitted, files: [listed('gone.ts')] },
    })
    list(ticks)
    fireEvent.click(screen.getByText(name))
    expect(vi.mocked(open).mock.calls).toEqual(
      opened ? [['review', revealParams(opened, NOW)]] : [],
    )
    expect(vi.mocked(ticks.togglePath).mock.calls).toEqual(ticked ? [[ticked]] : [])
  })
})
