import { act } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { deferred } from '@/__tests__/__fixtures__/deferred'
import type { ShownMarks } from '@/viewed/feed/shown-marks'
import type { StoredMarks } from '@/viewed/feed/stored-marks'
import { readMarks, sendChange } from '@/viewed/feed/viewed-api'
import { ViewedFeed } from '@/viewed/feed/viewed-feed'

vi.mock('@/viewed/feed/viewed-api', () => ({ readMarks: vi.fn(), sendChange: vi.fn() }))

const readMock = vi.mocked(readMarks)

const sendMock = vi.mocked(sendChange)

const A = { path: 'a.ts', signature: 'new' }

function stored(marks: Record<string, string>): StoredMarks {
  return { owner: 'owner', marks: new Map(Object.entries(marks)) }
}

function setup() {
  const reading = deferred<StoredMarks>()
  readMock.mockReturnValueOnce(reading.promise)
  const show = vi.fn<(shown: ShownMarks) => void>()
  const feed = new ViewedFeed('w', show)
  void feed.read()
  const shown = () => Object.fromEntries(show.mock.lastCall?.[0].marks ?? [])
  const answer = (marks: Record<string, string>) => act(async () => reading.resolve(stored(marks)))
  return { feed, show, shown, answer }
}

beforeEach(() => {
  readMock.mockReset()
  sendMock.mockReset()
  sendMock.mockResolvedValue()
})

describe('ViewedFeed', () => {
  it('keeps what changed while the marks were being read', async () => {
    const { feed, shown, answer } = setup()
    feed.hear({ workspace: 'other', marked: { 'x.ts': 'x' } })
    feed.hear({ workspace: 'owner', cleared: ['b.ts'] })
    feed.change({ marks: [A], viewed: true })
    expect(shown()).toEqual({ 'a.ts': 'new' })

    await answer({ 'b.ts': 'b', 'c.ts': 'c' })

    expect(shown()).toEqual({ 'a.ts': 'new', 'c.ts': 'c' })
  })

  it.each([
    { workspace: 'owner', shows: { 'a.ts': 'a' } },
    { workspace: 'other', shows: { 'b.ts': 'b' } },
  ])('hears a change to the marks of $workspace', async ({ workspace, shows }) => {
    const { feed, shown, answer } = setup()
    await answer({ 'b.ts': 'b' })

    feed.hear({ workspace, marked: { 'a.ts': 'a' }, cleared: ['b.ts'] })

    expect(shown()).toEqual(shows)
  })

  it('reads the marks again when git refuses a change', async () => {
    const { feed, shown, answer } = setup()
    await answer({ 'b.ts': 'b' })
    sendMock.mockRejectedValueOnce(new Error('refused'))
    readMock.mockResolvedValueOnce(stored({ 'b.ts': 'b' }))

    await act(async () => feed.change({ marks: [A], viewed: true }))

    expect(shown()).toEqual({ 'b.ts': 'b' })
    expect(readMock).toHaveBeenCalledTimes(2)
  })

  it('says nothing any more once it is stopped', async () => {
    const { feed, show, answer } = setup()
    feed.stop()

    await answer({ 'a.ts': 'a' })

    expect(show).not.toHaveBeenCalled()
  })
})
