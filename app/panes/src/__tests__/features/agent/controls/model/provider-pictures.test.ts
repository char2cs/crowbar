import { renderHook, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { provider } from '@/__tests__/__fixtures__/chat/agent-chat'
import { useProviderPictures } from '@/features/agent/controls/model/provider-pictures'

const BROKEN = '<broken/>'

class DrawnImage {
  onload: () => void = () => undefined
  onerror: () => void = () => undefined

  set src(url: string) {
    const settle = decodeURIComponent(url).endsWith(BROKEN) ? this.onerror : this.onload
    queueMicrotask(() => settle())
  }
}

beforeEach(() => {
  vi.stubGlobal('Image', DrawnImage)
  const context = { drawImage: vi.fn() } as unknown as CanvasRenderingContext2D
  vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(context as never)
  vi.spyOn(HTMLCanvasElement.prototype, 'toDataURL').mockReturnValue('data:image/png;base64,AAAA')
})

afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

describe('useProviderPictures', () => {
  it.each([
    ['an icon, as a picture without the address in front', '<svg/>', 'AAAA'],
    ['no icon', '', null],
    ['an icon nobody can draw', BROKEN, null],
  ])('has %s', async (_name, icon, picture) => {
    const agents = [provider('one', 'Agent One', { icon })]
    const { result } = renderHook(() => useProviderPictures(agents))
    await waitFor(() => expect(result.current).toEqual({ one: picture }))
  })
})
