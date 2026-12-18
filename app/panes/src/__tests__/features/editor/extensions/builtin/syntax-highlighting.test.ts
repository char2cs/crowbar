import { afterEach, describe, expect, it, vi } from 'vitest'
import { setSyntaxHighlightingFilePath } from '@/features/editor/extensions/builtin/syntax-highlighting'

afterEach(() => vi.restoreAllMocks())

describe('setSyntaxHighlightingFilePath', () => {
  it('announces the file whose highlighting needs a refresh', async () => {
    const received: unknown[] = []
    const listener = (event: Event) => received.push((event as CustomEvent).detail)
    window.addEventListener('syntax-highlighting-refresh', listener)

    await setSyntaxHighlightingFilePath('/ws/a.ts')

    window.removeEventListener('syntax-highlighting-refresh', listener)
    expect(received).toEqual([{ filePath: '/ws/a.ts' }])
  })
})
