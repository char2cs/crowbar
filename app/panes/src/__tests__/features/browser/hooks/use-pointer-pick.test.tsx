import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const api = vi.hoisted(() => ({ evaluate: vi.fn(), copyText: vi.fn() }))
vi.mock('@/lib/browser/browser-bridge', () => ({ browserApi: api }))
const toasts = vi.hoisted(() => ({ success: vi.fn() }))
vi.mock('@/features/window/stores/notice/toast-store', () => ({ toast: toasts }))

import { usePointerPick } from '@/features/browser/hooks/use-pointer-pick'

const picked = {
  kind: 'element',
  title: 'T',
  url: 'https://a.test/',
  items: [{ s: '#a', tag: 'p', role: '', name: '', text: 'A', r: [1, 2, 3, 4], h: '', i: 0 }],
  more: 0,
  box: [1, 2, 3, 4],
}

describe('usePointerPick', () => {
  beforeEach(() => {
    api.evaluate.mockReset()
    api.copyText.mockReset().mockResolvedValue(undefined)
    toasts.success.mockClear()
  })

  it.each([
    {
      name: 'picks, copies and returns to idle',
      run: async () => {
        api.evaluate.mockResolvedValueOnce(JSON.stringify(picked))
        const { result } = renderHook(() => usePointerPick({ bufferId: 'b1', visible: true }))
        await act(async () => result.current.toggle())
        expect(api.copyText).toHaveBeenCalledOnce()
        expect(toasts.success).toHaveBeenCalledWith('Pointer copied', undefined)
        expect(result.current.picking).toBe(false)
      },
    },
    {
      name: 'cancels the page pick when the tab leaves the screen',
      run: async () => {
        api.evaluate.mockImplementation((_id: string, body: string) =>
          body.includes('"pick"') ? new Promise<string>(() => {}) : Promise.resolve('true'),
        )
        const { result, rerender } = renderHook(
          ({ visible }) => usePointerPick({ bufferId: 'b1', visible }),
          { initialProps: { visible: true } },
        )
        act(() => result.current.toggle())
        expect(result.current.picking).toBe(true)
        rerender({ visible: false })
        expect(api.evaluate).toHaveBeenLastCalledWith(
          'b1',
          expect.stringContaining('"cancelPick"'),
          5000,
        )
      },
    },
  ])('$name', async ({ run }) => {
    await run()
  })
})
