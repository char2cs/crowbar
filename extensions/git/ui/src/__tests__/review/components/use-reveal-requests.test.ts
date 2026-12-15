import { act, renderHook } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import type { ReviewCodeViewHandle } from '@/review/components/diff/review-code-view-handle'
import type { FileReveal } from '@/review/components/file-reveal'
import type { LineRequest } from '@/review/components/line-request'
import { useRevealRequests } from '@/review/components/use-reveal-requests'

function handle(): ReviewCodeViewHandle {
  return { revealFile: vi.fn(), revealLine: vi.fn() }
}

interface Inputs {
  reveal?: FileReveal
  line?: LineRequest
  commit?: string
}

function setup(initial: Inputs) {
  const surface = handle()
  const hook = renderHook(
    (inputs: Inputs) => useRevealRequests(inputs.reveal, inputs.line, inputs.commit),
    { initialProps: initial },
  )
  return { surface, hook }
}

describe('useRevealRequests', () => {
  it('does not reveal the same file request twice', () => {
    const { surface, hook } = setup({ reveal: { path: 'a.ts', nonce: 1 } })

    act(() => hook.result.current.attachSurface(surface))
    hook.rerender({ reveal: { path: 'a.ts', nonce: 1 } })
    hook.rerender({ reveal: { path: 'b.ts', nonce: 2 } })

    expect(vi.mocked(surface.revealFile).mock.calls).toEqual([['a.ts'], ['b.ts']])
  })

  it('does not reveal files while a single commit is shown', () => {
    const { surface, hook } = setup({ reveal: { path: 'a.ts', nonce: 1 }, commit: 'abc' })

    act(() => hook.result.current.attachSurface(surface))

    expect(surface.revealFile).not.toHaveBeenCalled()
  })

  it.each([
    {
      name: 'file',
      inputs: { reveal: { path: 'a.ts', nonce: 1 } },
      method: 'revealFile',
      args: ['a.ts'],
    },
    {
      name: 'line',
      inputs: { line: { path: 'a.ts', lineNumber: 4, side: 'new', nonce: 1 } },
      method: 'revealLine',
      args: ['a.ts', 4, 'new'],
    },
  ] as const)(
    'reveals a requested $name once the surface is attached',
    ({ inputs, method, args }) => {
      const { surface, hook } = setup(inputs)

      act(() => hook.result.current.attachSurface(surface))

      expect(vi.mocked(surface[method]).mock.calls).toEqual([args])
      expect(hook.result.current.surfaceRef.current).toBe(surface)
    },
  )
})
