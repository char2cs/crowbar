import { events, request } from '@crowbar/pane-sdk'
import { fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { BOX } from '@/__tests__/__fixtures__/phone/merge-card-state'
import { CardChanges } from '@/changes/phone/card/card-changes'
import type { MergeBox } from '@/changes/merge/card/merge-box'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), open: vi.fn(), events: { on: vi.fn() } }))

const requestMock = vi.mocked(request)

const FILES = [listed('a.ts'), listed('b.ts')]

function serve(refused?: string) {
  requestMock.mockImplementation(async (action, args) => {
    if (action === refused) throw new Error('the hook said no')
    if (action === 'git.viewed') return { workspace: 'f1', marks: {}, next: null }
    if (action !== 'git.diff') return {}
    return { files: Object(args).uncommitted ? [FILES[1]] : FILES, next: null }
  })
}

function show(box: MergeBox) {
  const status = { branch: 'feature', parent: 'main', threads: {}, merge: box, error: null }
  render(<CardChanges folderId="f1" status={status} box={box} refresh={vi.fn()} />)
}

beforeEach(() => {
  requestMock.mockReset()
  vi.mocked(events.on).mockReturnValue(() => {})
})

describe('CardChanges', () => {
  it('keeps Commit closed at first, with no ticks', async () => {
    serve()
    show({ ...BOX, uncommitted: 1 })
    await screen.findByText('a.ts')
    expect(screen.queryByRole('checkbox')).toBeNull()
    expect(screen.queryByRole('textbox')).toBeNull()
  })

  it('ticks the uncommitted files while Commit is open, and commits the ticked ones', async () => {
    serve()
    show({ ...BOX, uncommitted: 1 })
    fireEvent.click(await screen.findByRole('button', { name: 'Commit' }))

    expect(await screen.findByRole('checkbox', { name: 'Commit b.ts' })).toBeTruthy()
    expect(screen.getAllByRole('checkbox')).toHaveLength(1)

    fireEvent.change(screen.getByRole('textbox'), { target: { value: 'fix' } })
    fireEvent.click(await screen.findByRole('button', { name: 'Commit 1 change' }))
    expect(requestMock).toHaveBeenCalledWith('git.commit', {
      workspace: 'f1',
      message: 'fix',
      paths: ['b.ts'],
      skipped: [],
    })
  })

  it('takes the ticks away when Commit is closed again', async () => {
    serve()
    show({ ...BOX, uncommitted: 1 })
    const head = await screen.findByRole('button', { name: 'Commit' })
    fireEvent.click(head)
    await screen.findByRole('checkbox')
    fireEvent.click(head)
    expect(screen.queryByRole('checkbox')).toBeNull()
  })

  it.each([
    ['nothing is uncommitted', { ...BOX, uncommitted: 0 }],
    ['the branch is merged', { ...BOX, uncommitted: 1, merged: true }],
  ])('offers no Commit when %s', async (_name, box) => {
    serve()
    show(box)
    await screen.findByText('a.ts')
    expect(screen.queryByRole('button', { name: 'Commit' })).toBeNull()
  })

  it('says what went wrong outside the rows that open', async () => {
    serve('git.merge')
    show({ ...BOX, uncommitted: 0 })
    fireEvent.click(await screen.findByRole('button', { name: 'Merge into main' }))
    fireEvent.click(screen.getByRole('button', { name: 'Create merge commit' }))
    expect(await screen.findByText('the hook said no')).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: 'Merge into main' }))
    expect(screen.getByText('the hook said no')).toBeTruthy()
  })
})
