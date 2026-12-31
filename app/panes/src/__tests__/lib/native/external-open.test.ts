import { afterEach, describe, expect, it, vi } from 'vitest'
import { enterShell, leaveShell } from '@/__tests__/__fixtures__/shell/in-shell'
import { openExternalUrl } from '@/lib/native/external-open'

afterEach(() => {
  vi.restoreAllMocks()
  leaveShell()
})

const OPENABLE = [
  'https://example.com/a',
  'http://example.com',
  'mailto:me@example.com',
  'tel:+15551234567',
]

const REFUSED = [
  'javascript:alert(1)',
  ' javascript:alert(1)',
  'JaVaScRiPt:alert(1)',
  'data:text/html,<script>alert(1)</script>',
  'file:///etc/passwd',
  'vscode://file/etc/passwd',
  'crowbar://local/v1/projects',
  '//evil.example/x',
  'https:',
  '',
]

describe('openExternalUrl in the browser', () => {
  it.each(OPENABLE)('opens %s in a new tab with no opener', async (url) => {
    const open = vi.spyOn(window, 'open').mockReturnValue(null)
    await openExternalUrl(url)
    expect(open).toHaveBeenCalledExactlyOnceWith(url, '_blank', 'noopener,noreferrer')
  })

  it.each(REFUSED)('refuses %j and opens nothing', async (url) => {
    const open = vi.spyOn(window, 'open').mockReturnValue(null)
    await expect(openExternalUrl(url)).rejects.toThrow(/not a web, mail or phone link/)
    expect(open).not.toHaveBeenCalled()
  })
})

describe('openExternalUrl in the shell', () => {
  it('asks the shell to open a web link, and refuses anything else before it', async () => {
    const post = vi.spyOn(enterShell(), 'post')
    const open = vi.spyOn(window, 'open').mockReturnValue(null)

    await openExternalUrl('https://example.com/a')
    await expect(openExternalUrl('file:///etc/passwd')).rejects.toThrow()

    expect(post.mock.calls.map(([frame]) => JSON.parse(frame))).toEqual([
      { sdk: 1, kind: 'shell.openExternal', url: 'https://example.com/a' },
    ])
    expect(open).not.toHaveBeenCalled()
  })
})
