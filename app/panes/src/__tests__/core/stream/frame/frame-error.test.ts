import { describe, expect, it } from 'vitest'
import { FrameError } from '@/core/stream/frame/frame-error'

describe('FrameError', () => {
  it.each([
    { scope: undefined },
    { scope: 'chat' },
  ])('keeps scope $scope', ({ scope }) => {
    const error = new FrameError('bad frame', scope)
    expect(error.scope).toBe(scope)
    expect(error.name).toBe('FrameError')
    expect(error.message).toBe('bad frame')
  })
})
