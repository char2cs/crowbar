import { describe, expect, it, vi } from 'vitest'
import { SendMemo } from '@/features/agent/composer/plate/shape/send-memo'

describe('SendMemo', () => {
  it('derives once per draft and again when the draft changes', () => {
    const memo = new SendMemo()
    const derive = vi.fn((draft: string) => draft.toUpperCase())

    expect(memo.resolve('a', derive)).toBe('A')
    expect(memo.resolve('a', derive)).toBe('A')
    expect(derive).toHaveBeenCalledTimes(1)
    expect(memo.resolve('b', derive)).toBe('B')
    expect(derive).toHaveBeenCalledTimes(2)
  })
})
