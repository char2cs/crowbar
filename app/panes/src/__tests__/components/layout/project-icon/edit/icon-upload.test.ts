import { beforeEach, describe, expect, it, vi } from 'vitest'

const { apiFetch, readDesktopFile } = vi.hoisted(() => ({
  apiFetch: vi.fn().mockResolvedValue(undefined),
  readDesktopFile: vi.fn(),
}))
vi.mock('@/lib/api/fetch', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/api/fetch')>()),
  apiFetch,
}))
vi.mock('@/lib/bridge/desktop-file-upload', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/bridge/desktop-file-upload')>()),
  readDesktopFile,
}))

import { putIconFile } from '@/components/layout/project-icon/edit/icon-upload'

beforeEach(() => {
  vi.clearAllMocks()
  readDesktopFile.mockResolvedValue(new File(['x'], 'icon.png', { type: 'image/png' }))
})

describe('putIconFile', () => {
  it('hands a local daemon the path on this machine', async () => {
    await putIconFile('/v1/projects/p1/icon', '/Users/me/icon.png')

    expect(apiFetch).toHaveBeenCalledExactlyOnceWith('/v1/projects/p1/icon', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ path: '/Users/me/icon.png' }),
    })
    expect(readDesktopFile).not.toHaveBeenCalled()
  })

  it('sends a remote daemon the image bytes as multipart, never the path', async () => {
    await putIconFile('crowbar://h1/v1/projects/p1/icon', '/Users/me/icon.png')

    expect(readDesktopFile).toHaveBeenCalledWith('/Users/me/icon.png', expect.any(Object))
    const [url, init] = apiFetch.mock.calls[0] as [string, RequestInit]
    expect(url).toBe('crowbar://h1/v1/projects/p1/icon')
    expect((init.headers as Record<string, string>)['Content-Type']).toMatch(
      /^multipart\/form-data; boundary=/,
    )
    expect(new TextDecoder().decode(init.body as Uint8Array)).not.toContain('/Users/me')
  })
})
