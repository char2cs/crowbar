import { events } from '@crowbar/pane-sdk'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { followMarks, followThreads } from '@/frame/follow-review'

vi.mock('@crowbar/pane-sdk', () => ({ events: { on: vi.fn() } }))

const onMock = vi.mocked(events.on)

const stop = vi.fn()

beforeEach(() => {
  onMock.mockReset()
  onMock.mockReturnValue(stop)
})

describe('the review event', () => {
  it.each([
    { name: 'new marks', payload: { workspace: 'o', marked: { a: 's' } }, marks: 1, threads: 0 },
    { name: 'cleared marks', payload: { workspace: 'o', cleared: ['a'] }, marks: 1, threads: 0 },
    { name: 'changed comments', payload: { workspace: 'o' }, marks: 0, threads: 1 },
    { name: 'nothing in particular', payload: null, marks: 0, threads: 1 },
  ])('tells only the ones concerned about $name', ({ payload, marks, threads }) => {
    const onMarks = vi.fn()
    const onThreads = vi.fn()

    expect(followMarks(onMarks)).toBe(stop)
    expect(followThreads(onThreads)).toBe(stop)
    onMock.mock.calls.forEach(([name, handler]) => {
      expect(name).toBe('git.review-changed')
      handler(payload)
    })

    expect(onMarks).toHaveBeenCalledTimes(marks)
    expect(onThreads).toHaveBeenCalledTimes(threads)
  })
})
