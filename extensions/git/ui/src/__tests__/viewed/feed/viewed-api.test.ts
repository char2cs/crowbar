import { request } from '@crowbar/pane-sdk'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { readMarks, sendChange } from '@/viewed/feed/viewed-api'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn() }))

const requestMock = vi.mocked(request)

const MARKS = Array.from({ length: 5_001 }, (_, at) => ({ path: `f${at}`, signature: 's' }))

function sent(): Record<string, unknown>[] {
  return requestMock.mock.calls.map(([, args]) => args as Record<string, unknown>)
}

beforeEach(() => {
  requestMock.mockReset()
  requestMock.mockResolvedValue(null)
})

describe('viewed api', () => {
  it('reads every page of the marks and who owns them', async () => {
    requestMock.mockResolvedValueOnce({ workspace: 'owner', marks: { a: '1' }, next: 'b' })
    requestMock.mockResolvedValueOnce({ workspace: 'owner', marks: { b: '2' }, next: null })

    const { owner, marks } = await readMarks('w')

    expect(owner).toBe('owner')
    expect(Object.fromEntries(marks)).toEqual({ a: '1', b: '2' })
    expect(sent()).toEqual([{ workspace: 'w' }, { workspace: 'w', from: 'b' }])
  })

  it.each([
    { name: 'marks', viewed: true, key: 'mark', last: [MARKS[5_000]] },
    { name: 'clears', viewed: false, key: 'clear', last: ['f5000'] },
  ])('$name a great many files in pieces', async ({ viewed, key, last }) => {
    await sendChange('w', { marks: MARKS, viewed })

    expect(sent()).toHaveLength(2)
    expect(sent()[0][key]).toHaveLength(5_000)
    expect(sent()[1]).toEqual({ workspace: 'w', [key]: last })
  })
})
